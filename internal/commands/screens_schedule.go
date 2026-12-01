package commands

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

// parseJSONFlag decodes a flag holding JSON, @path to a JSON file, or - for stdin.
func parseJSONFlag(flag, value string) (any, error) {
	var data []byte
	var err error
	switch {
	case value == "-":
		data, err = io.ReadAll(os.Stdin)
	case strings.HasPrefix(value, "@"):
		data, err = os.ReadFile(value[1:])
	default:
		data = []byte(value)
	}
	if err != nil {
		return nil, fmt.Errorf("--%s: %w", flag, err)
	}
	var out any
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, fmt.Errorf("invalid JSON for --%s: %w", flag, err)
	}
	return out, nil
}

// parseJSONObjectFlag is parseJSONFlag for flags that must hold a JSON object.
func parseJSONObjectFlag(flag, value string) (map[string]any, error) {
	parsed, err := parseJSONFlag(flag, value)
	if err != nil {
		return nil, err
	}
	object, ok := parsed.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("--%s must be a JSON object", flag)
	}
	return object, nil
}

type ScheduleBlock struct {
	Type          string  `json:"type"`
	Wday          *int    `json:"wday"`
	ChannelID     *int    `json:"channel_id"`
	FromTime      string  `json:"from_time"`
	ToTime        string  `json:"to_time"`
	Hour          *int    `json:"hour"`
	DeviceOff     bool    `json:"device_off"`
	AnimationType *string `json:"animation_type"`
}

type ChannelSchedule struct {
	Mode     string `json:"mode"`
	TimeZone string `json:"time_zone"`
	Template *struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	} `json:"template"`
	DayPlan      []ScheduleBlock `json:"day_plan"`
	WeekPlan     []ScheduleBlock `json:"week_plan"`
	NextChangeAt *string         `json:"next_change_at"`
	NextRebootAt *string         `json:"next_reboot_at"`
}

const planHelp = `A plan is a JSON array of blocks, given inline, as @file.json or - for stdin:
  {"type":"channel","channel_id":12,"from_time":"08:00","to_time":"16:00"}
  {"type":"night","from_time":"22:00","to_time":"06:00","device_off":false,"animation_type":"sleepy"}
  {"type":"reboot","hour":4}
Week plan blocks also have "wday" (0 = Sunday … 6 = Saturday). A plan replaces the whole plan;
gaps show the screen's standard channel. Times are in the time zone of the standard channel
(templates: each screen's own).`

func newScreensScheduleCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "schedule",
		Aliases: []string{"channel-schedule"},
		Short:   "Show or change a screen's channel schedule (day/week plan, night mode, reboot)",
	}
	cmd.AddCommand(newScheduleShowCmd(), newScheduleSetCmd(), newScheduleAddCmd(), newScheduleApplyTemplateCmd(),
		newScheduleClearCmd(), newScheduleTemplatesCmd())
	return cmd
}

func schedulePath(screenID string) string {
	return "/screens/" + screenID + "/channel_schedule"
}

func newScheduleShowCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "show <screen-id>",
		Short: "Show a screen's channel schedule",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			a := app(cmd)
			if a.JSONOutput {
				return getJSON(cmd, schedulePath(args[0]), nil)
			}
			var resp channelScheduleResponse
			if err := a.Client.Get(schedulePath(args[0]), nil, &resp); err != nil {
				return err
			}
			printSchedule(cmd, resp.Schedule)
			return nil
		},
	}
}

type channelScheduleResponse struct {
	Schedule ChannelSchedule `json:"channel_schedule"`
}

func printSchedule(cmd *cobra.Command, s ChannelSchedule) {
	fmt.Printf("Mode:        %s\n", s.Mode)
	fmt.Printf("Time zone:   %s\n", s.TimeZone)
	if s.Template != nil {
		fmt.Printf("Template:    %s (%d)\n", s.Template.Name, s.Template.ID)
	}
	if s.NextChangeAt != nil {
		fmt.Printf("Next change: %s\n", *s.NextChangeAt)
	}
	if s.NextRebootAt != nil {
		fmt.Printf("Next reboot: %s\n", *s.NextRebootAt)
	}
	printPlan(cmd, "Day plan", s.DayPlan, false)
	printPlan(cmd, "Week plan", s.WeekPlan, true)
}

var weekdays = []string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}

func printPlan(cmd *cobra.Command, title string, plan []ScheduleBlock, week bool) {
	fmt.Printf("\n%s:\n", title)
	if len(plan) == 0 {
		fmt.Println("  (empty: the standard channel all day)")
		return
	}
	headers := []string{"TYPE", "FROM", "TO", "DETAILS"}
	if week {
		headers = append([]string{"DAY"}, headers...)
	}
	rows := make([][]string, len(plan))
	for i, b := range plan {
		var details string
		switch b.Type {
		case "channel":
			if b.ChannelID != nil {
				details = "channel " + strconv.Itoa(*b.ChannelID)
			}
		case "night":
			var parts []string
			if b.DeviceOff {
				parts = append(parts, "display off")
			}
			if b.AnimationType != nil {
				parts = append(parts, "animation "+*b.AnimationType)
			}
			details = strings.Join(parts, ", ")
		case "reboot":
			if b.Hour != nil {
				details = fmt.Sprintf("in hour %02d", *b.Hour)
			}
		}
		row := []string{b.Type, b.FromTime, b.ToTime, details}
		if week {
			day := ""
			if b.Wday != nil && *b.Wday >= 0 && *b.Wday < len(weekdays) {
				day = weekdays[*b.Wday]
			}
			row = append([]string{day}, row...)
		}
		rows[i] = row
	}
	printTable(cmd, headers, rows)
}

// planBody collects --mode, --day-plan and --week-plan into a request body.
func planBody(cmd *cobra.Command, mode, dayPlan, weekPlan string) (map[string]any, error) {
	body := map[string]any{}
	setIfChanged(cmd, body, "mode", "mode", mode)
	for flag, value := range map[string]string{"day-plan": dayPlan, "week-plan": weekPlan} {
		if !cmd.Flags().Changed(flag) {
			continue
		}
		plan, err := parseJSONFlag(flag, value)
		if err != nil {
			return nil, err
		}
		if _, ok := plan.([]any); !ok {
			return nil, fmt.Errorf("--%s must be a JSON array of blocks", flag)
		}
		body[strings.ReplaceAll(flag, "-", "_")] = plan
	}
	return body, nil
}

func addPlanFlags(cmd *cobra.Command, mode, dayPlan, weekPlan *string) {
	cmd.Flags().StringVar(mode, "mode", "", "daily (uses the day plan) or weekly (uses the week plan)")
	cmd.Flags().StringVar(dayPlan, "day-plan", "", "Day plan blocks as JSON, @file or -")
	cmd.Flags().StringVar(weekPlan, "week-plan", "", "Week plan blocks as JSON, @file or -")
}

var writableScheduleFields = []string{"mode", "day_plan", "week_plan", "template_id"}

func scheduleData(value string) (map[string]any, error) {
	object, err := parseJSONObjectFlag("data", value)
	if err != nil {
		return nil, err
	}
	if inner, ok := object["channel_schedule"].(map[string]any); ok {
		object = inner
	}
	body := map[string]any{}
	for _, key := range writableScheduleFields {
		if v, ok := object[key]; ok && v != nil {
			body[key] = v
		}
	}
	return body, nil
}

func newScheduleSetCmd() *cobra.Command {
	var mode, dayPlan, weekPlan, data string
	var templateID int

	cmd := &cobra.Command{
		Use:   "set [screen-id|--ids <ids>|--all]",
		Short: "Change a screen's channel schedule, or apply a template",
		Long: "Omitted fields are left unchanged. --template-id applies a template and links the screen to it.\n" +
			"--data takes a channel_schedule object or the output of 'schedule show --json', so one screen's\n" +
			"schedule can be copied to others; --mode, --day-plan and --week-plan win over it.\n" +
			"With --ids or --all the screens are changed one by one, stopping at the first error.\n\n" + planHelp,
		Example: `  pintomind screens schedule set 42 --mode daily --day-plan '[{"type":"channel","channel_id":12,"from_time":"08:00","to_time":"16:00"},{"type":"reboot","hour":4}]'
  pintomind screens schedule set 42 --mode weekly --week-plan @week.json
  pintomind screens schedule set 42 --template-id 3
  pintomind screens schedule show 42 --json | pintomind screens schedule set --ids 43,44 --data -`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			body := map[string]any{}
			if cmd.Flags().Changed("data") {
				var err error
				if body, err = scheduleData(data); err != nil {
					return err
				}
			}
			flags, err := planBody(cmd, mode, dayPlan, weekPlan)
			if err != nil {
				return err
			}
			for k, v := range flags {
				body[k] = v
			}
			if cmd.Flags().Changed("template-id") {
				body["template_id"] = templateID
			}
			if _, ok := body["template_id"]; ok && len(body) > 1 {
				return errors.New("a template can't be combined with --mode or a plan")
			}
			if len(body) == 0 {
				return errors.New("provide --mode, --day-plan, --week-plan, --template-id or --data")
			}
			ids, err := scheduleTargets(cmd, args)
			if err != nil {
				return err
			}
			return putSchedules(cmd, ids, body, "Updated the channel schedule")
		},
	}
	addTargetFlags(cmd)
	addPlanFlags(cmd, &mode, &dayPlan, &weekPlan)
	cmd.Flags().IntVar(&templateID, "template-id", 0, "Apply this channel schedule template")
	cmd.Flags().StringVar(&data, "data", "", "channel_schedule JSON (or 'show --json' output), @file or -")
	return cmd
}

func newScheduleAddCmd() *cobra.Command {
	var channelID, wday, rebootHour int
	var from, to, animation string
	var night, deviceOff bool

	cmd := &cobra.Command{
		Use:   "add <screen-id> (--channel <id> | --night | --reboot <hour>) [--from HH:MM --to HH:MM] [--wday 0-6]",
		Short: "Add one block to a screen's day plan, or to its week plan with --wday",
		Long: "Adds a block to the plan and keeps the others. The server refuses a block that overlaps another;\n" +
			"change the plan with 'schedule set' instead. Adding to the week plan doesn't switch the mode: use\n" +
			"'schedule set <id> --mode weekly'.",
		Example: `  pintomind screens schedule add 42 --channel 12 --from 07:00 --to 09:30
  pintomind screens schedule add 42 --night --from 23:00 --to 06:00 --animation sleepy
  pintomind screens schedule add 42 --reboot 2
  pintomind screens schedule add 42 --channel 14 --wday 5 --from 15:00 --to 17:00`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			block := map[string]any{}
			kinds := 0
			if cmd.Flags().Changed("channel") {
				kinds++
				block["type"], block["channel_id"] = "channel", channelID
			}
			if night {
				kinds++
				block["type"], block["device_off"] = "night", deviceOff
				if animation != "" {
					block["animation_type"] = animation
				}
			}
			if cmd.Flags().Changed("reboot") {
				kinds++
				block["type"], block["hour"] = "reboot", rebootHour
			}
			if kinds != 1 {
				return errors.New("pass exactly one of --channel, --night or --reboot")
			}
			if block["type"] != "reboot" {
				if from == "" || to == "" {
					return fmt.Errorf("--from and --to are required for a %s block", block["type"])
				}
				block["from_time"], block["to_time"] = from, to
			}
			plan := "day_plan"
			if cmd.Flags().Changed("wday") {
				plan = "week_plan"
				block["wday"] = wday
			}

			var current struct {
				Schedule map[string]any `json:"channel_schedule"`
			}
			if err := app(cmd).Client.Get(schedulePath(args[0]), nil, &current); err != nil {
				return err
			}
			blocks, _ := current.Schedule[plan].([]any)
			blocks = append(blocks, block)
			return putSchedules(cmd, []string{args[0]}, map[string]any{plan: blocks},
				fmt.Sprintf("Added a %s block to the %s", block["type"], strings.ReplaceAll(plan, "_", " ")))
		},
	}
	cmd.Flags().IntVar(&channelID, "channel", 0, "Channel to show")
	cmd.Flags().BoolVar(&night, "night", false, "Night mode block")
	cmd.Flags().IntVar(&rebootHour, "reboot", 0, "Reboot within this hour (0-23)")
	cmd.Flags().StringVar(&from, "from", "", "Start time HH:MM")
	cmd.Flags().StringVar(&to, "to", "", "End time HH:MM (24:00 for end of day; before --from runs past midnight)")
	cmd.Flags().IntVar(&wday, "wday", 0, "Weekday for the week plan, 0 = Sunday")
	cmd.Flags().BoolVar(&deviceOff, "device-off", false, "Night mode: turn the display off (PieOS screens)")
	cmd.Flags().StringVar(&animation, "animation", "", "Night mode animation: sleepy or sleepy_rooster")
	return cmd
}

func newScheduleApplyTemplateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "apply-template [screen-id|--ids <ids>|--all] <template-id>",
		Short: "Give screens a channel schedule template and link them to it",
		Example: `  pintomind screens schedule apply-template 42 4
  pintomind screens schedule apply-template --ids 1,2,3 4`,
		Args: cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			templateID, err := atoiArg(args[len(args)-1], "template-id")
			if err != nil {
				return err
			}
			ids, err := scheduleTargets(cmd, args[:len(args)-1])
			if err != nil {
				return err
			}
			return putSchedules(cmd, ids, map[string]any{"template_id": templateID}, fmt.Sprintf("Applied template %d", templateID))
		},
	}
	addTargetFlags(cmd)
	return cmd
}

func newScheduleClearCmd() *cobra.Command {
	var force bool
	cmd := &cobra.Command{
		Use:   "clear [screen-id|--ids <ids>|--all]",
		Short: "Remove a screen's channel schedule (standard channel all day, no night mode or reboot)",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ids, err := scheduleTargets(cmd, args)
			if err != nil {
				return err
			}
			question := fmt.Sprintf("Remove the channel schedule of screen %s?", ids[0])
			if len(ids) > 1 {
				question = fmt.Sprintf("Remove the channel schedule of %d screens?", len(ids))
			}
			if ok, err := confirmAction(question, force); !ok {
				return err
			}
			if len(ids) == 1 {
				return sendJSON(cmd, "DELETE", schedulePath(ids[0]), nil)
			}
			for _, id := range ids {
				if err := app(cmd).Client.Delete(schedulePath(id)); err != nil {
					return fmt.Errorf("screen %s: %w", id, err)
				}
				fmt.Printf("Removed the channel schedule of screen %s\n", id)
			}
			return nil
		},
	}
	addTargetFlags(cmd)
	cmd.Flags().BoolVar(&force, "force", false, "Skip confirmation prompt")
	return cmd
}

func scheduleTargets(cmd *cobra.Command, args []string) ([]string, error) {
	ids, _ := cmd.Flags().GetString("ids")
	all, _ := cmd.Flags().GetBool("all")
	single := ""
	if len(args) > 0 {
		single = args[0]
	}
	if single != "" && (ids != "" || all) {
		return nil, errors.New("give a screen ID or --ids/--all, not both")
	}
	targets, _, err := resolveScreenIDs(cmd, single, ids, all)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, id := range strings.Split(targets, ",") {
		if id = strings.TrimSpace(id); id != "" {
			out = append(out, id)
		}
	}
	return out, nil
}

func putSchedules(cmd *cobra.Command, ids []string, schedule map[string]any, done string) error {
	a := app(cmd)
	body := map[string]any{"channel_schedule": schedule}
	for _, id := range ids {
		var raw json.RawMessage
		if err := a.Client.Put(schedulePath(id), body, &raw); err != nil {
			if len(ids) > 1 {
				return fmt.Errorf("screen %s: %w", id, err)
			}
			return err
		}
		switch {
		case a.JSONOutput:
			printJSON(raw)
		case len(ids) == 1:
			var resp channelScheduleResponse
			if err := json.Unmarshal(raw, &resp); err != nil {
				return err
			}
			fmt.Printf("%s\n\n", done)
			printSchedule(cmd, resp.Schedule)
		default:
			fmt.Printf("%s: screen %s\n", done, id)
		}
	}
	return nil
}

type ScheduleTemplate struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Mode      string `json:"mode"`
	ScreenIDs []int  `json:"screen_ids"`
	UpdatedAt string `json:"updated_at"`
}

func newScheduleTemplatesCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "templates",
		Short: "Manage channel schedule templates that screens can share",
	}

	var sortBy, fields string
	list := &cobra.Command{
		Use:   "list",
		Short: "List channel schedule templates",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			a := app(cmd)
			q := url.Values{}
			setStringIf(q, "sort_by", sortBy)
			setStringIf(q, "fields", fields)
			applyPagination(cmd, q)
			if a.JSONOutput || fields != "" {
				return getJSON(cmd, "/channel_schedule_templates", q)
			}
			var resp struct {
				Total      int                `json:"total"`
				Pagination *Pagination        `json:"pagination"`
				Items      []ScheduleTemplate `json:"items"`
			}
			if err := a.Client.Get("/channel_schedule_templates", q, &resp); err != nil {
				return err
			}
			printTotal(resp.Total, resp.Pagination)
			rows := make([][]string, len(resp.Items))
			for i, t := range resp.Items {
				screens := make([]string, len(t.ScreenIDs))
				for j, id := range t.ScreenIDs {
					screens[j] = strconv.Itoa(id)
				}
				rows[i] = []string{strconv.Itoa(t.ID), t.Name, t.Mode, strings.Join(screens, ","), t.UpdatedAt}
			}
			printTable(cmd, []string{"ID", "NAME", "MODE", "SCREENS", "UPDATED AT"}, rows)
			return nil
		},
	}
	list.Flags().StringVar(&sortBy, "sort-by", "", "Sort field, e.g. name or updated_at:desc")
	addFieldsFlag(list, &fields)
	addPaginationFlags(list, 200)

	show := &cobra.Command{
		Use:   "show <id>",
		Short: "Show a channel schedule template",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return getJSON(cmd, "/channel_schedule_templates/"+args[0], nil)
		},
	}

	cmd.AddCommand(list, show, newScheduleTemplateWriteCmd(true), newScheduleTemplateWriteCmd(false))

	var force bool
	del := &cobra.Command{
		Use:   "delete <id>",
		Short: "Delete a template (linked screens keep their schedules)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if ok, err := confirmAction(fmt.Sprintf("Delete channel schedule template %s?", args[0]), force); !ok {
				return err
			}
			return runDelete(cmd, "/channel_schedule_templates/"+args[0], "template "+args[0])
		},
	}
	del.Flags().BoolVar(&force, "force", false, "Skip confirmation prompt")
	cmd.AddCommand(del)
	return cmd
}

func newScheduleTemplateWriteCmd(create bool) *cobra.Command {
	var name, mode, dayPlan, weekPlan string
	use, short, nargs := "update <id>", "Change a template (linked screens get the new schedule)", 1
	if create {
		use, short, nargs = "create --name <name>", "Create a channel schedule template", 0
	}
	cmd := &cobra.Command{
		Use:   use,
		Short: short,
		Long:  short + ".\n\n" + planHelp,
		Args:  cobra.ExactArgs(nargs),
		RunE: func(cmd *cobra.Command, args []string) error {
			body, err := planBody(cmd, mode, dayPlan, weekPlan)
			if err != nil {
				return err
			}
			setIfChanged(cmd, body, "name", "name", name)
			if len(body) == 0 {
				return errors.New("provide at least one field")
			}
			wrapped := map[string]any{"channel_schedule_template": body}
			if create {
				return sendJSON(cmd, "POST", "/channel_schedule_templates", wrapped)
			}
			return sendJSON(cmd, "PATCH", "/channel_schedule_templates/"+args[0], wrapped)
		},
	}
	cmd.Flags().StringVar(&name, "name", "", "Template name, unique per account")
	addPlanFlags(cmd, &mode, &dayPlan, &weekPlan)
	if create {
		_ = cmd.MarkFlagRequired("name")
	}
	return cmd
}
