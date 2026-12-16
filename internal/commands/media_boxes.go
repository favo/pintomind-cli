package commands

import (
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

type MediaBox struct {
	ID        int    `json:"id"`
	Type      string `json:"type"`
	UUID      string `json:"uuid"`
	PostID    int    `json:"post_id"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type MediaBoxesResponse struct {
	Total      int         `json:"total"`
	Pagination *Pagination `json:"pagination,omitempty"`
	Items      []MediaBox  `json:"items"`
}

func NewMediaBoxesCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "media-boxes",
		Short: "Manage media boxes for plain post media slots",
	}
	cmd.AddCommand(newMediaBoxesListCmd())
	cmd.AddCommand(newMediaBoxesShowCmd())
	createCmd := newMediaBoxesCreateCmd()
	createCmd.AddCommand(newMediaBoxesCreateMediaCmd())
	createCmd.AddCommand(newMediaBoxesCreateIconCmd())
	createCmd.AddCommand(newMediaBoxesCreateEmojiCmd())
	createCmd.AddCommand(newMediaBoxesCreateGifCmd())
	createCmd.AddCommand(newMediaBoxesCreateUnsplashCmd())
	createCmd.AddCommand(newMediaBoxesCreateQRCodeCmd())
	createCmd.AddCommand(newMediaBoxesCreatePatternCmd())
	createCmd.AddCommand(newMediaBoxesCreateMascotCmd())
	createCmd.AddCommand(newMediaBoxesCreateHandCmd())
	cmd.AddCommand(createCmd)
	cmd.AddCommand(newMediaBoxesUpdateCmd())
	cmd.AddCommand(newMediaBoxesDeleteCmd())
	cmd.AddCommand(newSchemaSubCmd(map[string]string{
		"emoji":    "media_box_emoji",
		"gif":      "media_box_gif",
		"hand":     "media_box_hand",
		"icon":     "media_box_icon",
		"mascot":   "media_box_mascot",
		"media":    "media_box_image",
		"pattern":  "media_box_pattern",
		"qr-code":  "media_box_qr_code",
		"unsplash": "media_box_unsplash",
	}))
	return cmd
}

func newMediaBoxesListCmd() *cobra.Command {
	var boxType, postID, sortBy string

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List media boxes",
		RunE: func(cmd *cobra.Command, _ []string) error {
			a := app(cmd)
			q := url.Values{}
			if boxType != "" {
				q.Set("type", boxType)
			}
			if postID != "" {
				q.Set("post_id", postID)
			}
			if sortBy != "" {
				q.Set("sort_by", sortBy)
			}
			applyPagination(cmd, q)

			var resp MediaBoxesResponse
			if err := a.Client.Get("/media_boxes", q, &resp); err != nil {
				return err
			}
			if a.JSONOutput {
				printResponseJSON(a, resp)
				return nil
			}

			printTotal(resp.Total, resp.Pagination)
			rows := make([][]string, len(resp.Items))
			for i, mb := range resp.Items {
				postID := ""
				if mb.PostID != 0 {
					postID = strconv.Itoa(mb.PostID)
				}
				rows[i] = []string{
					strconv.Itoa(mb.ID),
					mb.Type,
					mb.UUID,
					postID,
					mb.CreatedAt,
				}
			}
			printTable(cmd, []string{"ID", "TYPE", "UUID", "POST_ID", "CREATED_AT"}, rows)
			return nil
		},
	}
	cmd.Flags().StringVar(&boxType, "type", "", "Filter by media box type alias (comma-separated)")
	cmd.Flags().StringVar(&postID, "post-id", "", "Filter by owning post ID")
	cmd.Flags().StringVar(&sortBy, "sort-by", "", "Sort field (created_at or updated_at, e.g. created_at:desc)")
	addPaginationFlags(cmd, 50)
	return cmd
}

func newMediaBoxesShowCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "show <id>",
		Short: "Show a media box",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			a := app(cmd)
			var resp map[string]any
			if err := a.Client.Get("/media_boxes/"+args[0], nil, &resp); err != nil {
				return err
			}
			printJSON(resp)
			return nil
		},
	}
}

func newMediaBoxesCreateCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "create",
		Short: "Create a media box",
	}
}

func newMediaBoxesUpdateCmd() *cobra.Command {
	var data string

	cmd := &cobra.Command{
		Use:   "update <id> --data '<json>'",
		Short: "Update a media box (type cannot be changed)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			a := app(cmd)
			mediaBox, err := parseJSONObjectFlag("data", data)
			if err != nil {
				return err
			}
			body := map[string]any{"media_box": mediaBox}
			var resp map[string]any
			if err := a.Client.Patch("/media_boxes/"+args[0], body, &resp); err != nil {
				return err
			}
			printJSON(resp)
			return nil
		},
	}
	cmd.Flags().StringVar(&data, "data", "", "Media box fields as JSON, @file or - for stdin (required)")
	_ = cmd.MarkFlagRequired("data")
	return cmd
}

func newMediaBoxesDeleteCmd() *cobra.Command {
	var force bool

	cmd := &cobra.Command{
		Use:   "delete <id>",
		Short: "Delete a media box",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			a := app(cmd)
			if ok, err := confirmAction(fmt.Sprintf("Delete media box %s?", args[0]), force); !ok {
				return err
			}
			if err := a.Client.Delete("/media_boxes/" + args[0]); err != nil {
				return err
			}
			fmt.Printf("Deleted media box %s\n", args[0])
			return nil
		},
	}
	cmd.Flags().BoolVar(&force, "force", false, "Skip confirmation prompt")
	return cmd
}

func newMediaBoxesCreateMediaCmd() *cobra.Command {
	var mediaID int
	var backgroundSize, backgroundFillType string
	var x, y, relativeSize float64

	cmd := &cobra.Command{
		Use:   "media --media-id <id>",
		Short: "Create a media box from a library media item",
		Example: `  pintomind media-boxes create media --media-id 42
  pintomind media-boxes create media --media-id 42 --background-size cover --x 0.5 --y 0.5`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			a := app(cmd)
			data := map[string]any{"media_id": mediaID}
			if backgroundSize != "" {
				data["background_size"] = backgroundSize
			}
			if backgroundFillType != "" {
				data["background_fill_type"] = backgroundFillType
			}
			if cmd.Flags().Changed("x") {
				data["x"] = x
			}
			if cmd.Flags().Changed("y") {
				data["y"] = y
			}
			if cmd.Flags().Changed("relative-size") {
				data["relative_size"] = relativeSize
			}
			return createMediaBoxAndPrint(a, "media", data)
		},
	}
	cmd.Flags().IntVar(&mediaID, "media-id", 0, "Media item ID (required)")
	cmd.Flags().StringVar(&backgroundSize, "background-size", "", "Background size: cover, contain")
	cmd.Flags().StringVar(&backgroundFillType, "background-fill-type", "", "Background fill type")
	cmd.Flags().Float64Var(&x, "x", 0, "Horizontal focal point (0.0–1.0)")
	cmd.Flags().Float64Var(&y, "y", 0, "Vertical focal point (0.0–1.0)")
	cmd.Flags().Float64Var(&relativeSize, "relative-size", 0, "Relative size (0.0–1.0)")
	_ = cmd.MarkFlagRequired("media-id")
	return cmd
}

func newMediaBoxesCreateIconCmd() *cobra.Command {
	var iconName, iconType string
	var relativeSize float64

	cmd := &cobra.Command{
		Use:   "icon --icon-name <name> [--icon-type <type>]",
		Short: "Create a media box from an icon",
		Example: `  pintomind media-boxes create icon --icon-name rocket-launch --icon-type regular
  pintomind media-boxes create icon --icon-name rocket-launch --icon-type duotone --relative-size 0.8`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			a := app(cmd)
			data := map[string]any{"icon_name": iconName}
			if iconType != "" {
				data["icon_type"] = iconType
			}
			if cmd.Flags().Changed("relative-size") {
				data["relative_size"] = relativeSize
			}
			return createMediaBoxAndPrint(a, "icon", data)
		},
	}
	cmd.Flags().StringVar(&iconName, "icon-name", "", "Icon name (required)")
	cmd.Flags().StringVar(&iconType, "icon-type", "", "Icon type: regular, thin, light, bold, fill, duotone (default regular)")
	cmd.Flags().Float64Var(&relativeSize, "relative-size", 0, "Relative size (0.0–1.0)")
	_ = cmd.MarkFlagRequired("icon-name")
	return cmd
}

func newMediaBoxesCreateEmojiCmd() *cobra.Command {
	var emoji string
	var relativeSize float64

	cmd := &cobra.Command{
		Use:   "emoji --emoji <char>",
		Short: "Create a media box from an emoji character",
		Example: `  pintomind media-boxes create emoji --emoji '✨'
  pintomind media-boxes create emoji --emoji '🎂' --relative-size 0.8`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			a := app(cmd)
			data := map[string]any{"emoji": emoji}
			if cmd.Flags().Changed("relative-size") {
				data["relative_size"] = relativeSize
			}
			return createMediaBoxAndPrint(a, "emoji", data)
		},
	}
	cmd.Flags().StringVar(&emoji, "emoji", "", "Emoji character (required)")
	cmd.Flags().Float64Var(&relativeSize, "relative-size", 0, "Relative size (0.0–1.0)")
	_ = cmd.MarkFlagRequired("emoji")
	return cmd
}

var mediaBoxPatterns = []string{"bokha", "polygon", "tiles", "radial"}

func newMediaBoxesCreatePatternCmd() *cobra.Command {
	var pattern string

	cmd := &cobra.Command{
		Use:   "pattern --pattern <" + strings.Join(mediaBoxPatterns, "|") + ">",
		Short: "Create a media box that draws a theme background pattern over a colour",
		Example: `  pintomind media-boxes create pattern --pattern radial
  pintomind media-boxes create pattern --pattern tiles`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if !slices.Contains(mediaBoxPatterns, pattern) {
				return fmt.Errorf("unknown pattern %q: use one of %s", pattern, strings.Join(mediaBoxPatterns, ", "))
			}
			return createMediaBoxAndPrint(app(cmd), "pattern", map[string]any{"pattern": pattern})
		},
	}
	cmd.Flags().StringVar(&pattern, "pattern", "", "Pattern: "+strings.Join(mediaBoxPatterns, ", ")+" (required)")
	_ = cmd.MarkFlagRequired("pattern")
	_ = cmd.RegisterFlagCompletionFunc("pattern", func(*cobra.Command, []string, string) ([]string, cobra.ShellCompDirective) {
		return mediaBoxPatterns, cobra.ShellCompDirectiveNoFileComp
	})
	return cmd
}

var (
	mascotAnimals = []string{"rooster", "bear", "dog", "cat", "pig", "penguin", "fox", "rabbit", "frog"}
	mascotMoods   = []string{"neutral", "sleepy", "love", "cool", "crying", "mind_blown", "star_struck", "party", "silly"}
	handGestures  = []string{"wave", "pointing", "thumbs_up", "fingers_crossed", "heart", "one_way", "point_right", "point_down", "point_left", "rock_on", "fist"}
)

func newMediaBoxesCreateMascotCmd() *cobra.Command {
	var animal, mood string
	var still bool

	cmd := &cobra.Command{
		Use:   "mascot --animal <animal> --mood <mood>",
		Short: "Create a media box with an animated mascot (an animal in a mood)",
		Example: `  pintomind media-boxes create mascot --animal cat --mood party
  pintomind media-boxes create mascot --animal penguin --mood cool --still`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := checkChoice("animal", animal, mascotAnimals); err != nil {
				return err
			}
			if err := checkChoice("mood", mood, mascotMoods); err != nil {
				return err
			}
			data := map[string]any{"animal": animal, "mood": mood}
			if still {
				data["animated"] = false
			}
			return createMediaBoxAndPrint(app(cmd), "mascot", data)
		},
	}
	cmd.Flags().StringVar(&animal, "animal", "", "Animal: "+strings.Join(mascotAnimals, ", ")+" (required)")
	cmd.Flags().StringVar(&mood, "mood", "", "Mood: "+strings.Join(mascotMoods, ", ")+" (required)")
	cmd.Flags().BoolVar(&still, "still", false, "Show the resting pose instead of the animation")
	_ = cmd.MarkFlagRequired("animal")
	_ = cmd.MarkFlagRequired("mood")
	_ = cmd.RegisterFlagCompletionFunc("animal", cobra.FixedCompletions(mascotAnimals, cobra.ShellCompDirectiveNoFileComp))
	_ = cmd.RegisterFlagCompletionFunc("mood", cobra.FixedCompletions(mascotMoods, cobra.ShellCompDirectiveNoFileComp))
	return cmd
}

func newMediaBoxesCreateHandCmd() *cobra.Command {
	var gesture string
	var still bool

	cmd := &cobra.Command{
		Use:   "hand --gesture <gesture>",
		Short: "Create a media box with an animated hand gesture",
		Long:  "Create a media box with an animated hand gesture. one_way is the index finger pointing up;\npoint_right, point_down and point_left point the other ways.",
		Example: `  pintomind media-boxes create hand --gesture wave
  pintomind media-boxes create hand --gesture point_right --still`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := checkChoice("gesture", gesture, handGestures); err != nil {
				return err
			}
			data := map[string]any{"gesture": gesture}
			if still {
				data["animated"] = false
			}
			return createMediaBoxAndPrint(app(cmd), "hand", data)
		},
	}
	cmd.Flags().StringVar(&gesture, "gesture", "", "Gesture: "+strings.Join(handGestures, ", ")+" (required)")
	cmd.Flags().BoolVar(&still, "still", false, "Show the resting pose instead of the animation")
	_ = cmd.MarkFlagRequired("gesture")
	_ = cmd.RegisterFlagCompletionFunc("gesture", cobra.FixedCompletions(handGestures, cobra.ShellCompDirectiveNoFileComp))
	return cmd
}

func checkChoice(flag, value string, choices []string) error {
	if !slices.Contains(choices, value) {
		return fmt.Errorf("unknown %s %q: use one of %s", flag, value, strings.Join(choices, ", "))
	}
	return nil
}

func newMediaBoxesCreateGifCmd() *cobra.Command {
	var gifID, backgroundSize, backgroundFillType string
	var x, y, relativeSize float64

	cmd := &cobra.Command{
		Use:   "gif --gif-id <id>",
		Short: "Create a media box from a Giphy GIF",
		Example: `  pintomind media-boxes create gif --gif-id xT9IgG50Fb7Mi0only
  pintomind media-boxes create gif --gif-id xT9IgG50Fb7Mi0only --background-size contain --x 0.5 --y 0.5`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			a := app(cmd)
			data := map[string]any{"gif_id": gifID}
			if backgroundSize != "" {
				data["background_size"] = backgroundSize
			}
			if backgroundFillType != "" {
				data["background_fill_type"] = backgroundFillType
			}
			if cmd.Flags().Changed("x") {
				data["x"] = x
			}
			if cmd.Flags().Changed("y") {
				data["y"] = y
			}
			if cmd.Flags().Changed("relative-size") {
				data["relative_size"] = relativeSize
			}
			return createMediaBoxAndPrint(a, "gif", data)
		},
	}
	cmd.Flags().StringVar(&gifID, "gif-id", "", "Giphy GIF ID (required)")
	cmd.Flags().StringVar(&backgroundSize, "background-size", "", "Background size: cover, contain")
	cmd.Flags().StringVar(&backgroundFillType, "background-fill-type", "", "Background fill type")
	cmd.Flags().Float64Var(&x, "x", 0, "Horizontal focal point (0.0–1.0)")
	cmd.Flags().Float64Var(&y, "y", 0, "Vertical focal point (0.0–1.0)")
	cmd.Flags().Float64Var(&relativeSize, "relative-size", 0, "Relative size (0.0–1.0)")
	_ = cmd.MarkFlagRequired("gif-id")
	return cmd
}

func newMediaBoxesCreateUnsplashCmd() *cobra.Command {
	var photoID, backgroundSize, backgroundFillType string
	var x, y, relativeSize float64

	cmd := &cobra.Command{
		Use:   "unsplash --photo-id <id>",
		Short: "Create a media box from an Unsplash photo",
		Example: `  pintomind media-boxes create unsplash --photo-id abc123
  pintomind media-boxes create unsplash --photo-id abc123 --background-size cover --x 0.3 --y 0.7`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			a := app(cmd)
			data := map[string]any{"photo_id": photoID}
			if backgroundSize != "" {
				data["background_size"] = backgroundSize
			}
			if backgroundFillType != "" {
				data["background_fill_type"] = backgroundFillType
			}
			if cmd.Flags().Changed("x") {
				data["x"] = x
			}
			if cmd.Flags().Changed("y") {
				data["y"] = y
			}
			if cmd.Flags().Changed("relative-size") {
				data["relative_size"] = relativeSize
			}
			return createMediaBoxAndPrint(a, "unsplash", data)
		},
	}
	cmd.Flags().StringVar(&photoID, "photo-id", "", "Unsplash photo ID (required)")
	cmd.Flags().StringVar(&backgroundSize, "background-size", "", "Background size: cover, contain")
	cmd.Flags().StringVar(&backgroundFillType, "background-fill-type", "", "Background fill type")
	cmd.Flags().Float64Var(&x, "x", 0, "Horizontal focal point (0.0–1.0)")
	cmd.Flags().Float64Var(&y, "y", 0, "Vertical focal point (0.0–1.0)")
	cmd.Flags().Float64Var(&relativeSize, "relative-size", 0, "Relative size (0.0–1.0)")
	_ = cmd.MarkFlagRequired("photo-id")
	return cmd
}

func newMediaBoxesCreateQRCodeCmd() *cobra.Command {
	var qrURL string

	cmd := &cobra.Command{
		Use:     "qr-code --url <url>",
		Short:   "Create a media box displaying a QR code",
		Example: `  pintomind media-boxes create qr-code --url https://example.com`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			a := app(cmd)
			return createMediaBoxAndPrint(a, "qr_code", map[string]any{"url": qrURL})
		},
	}
	cmd.Flags().StringVar(&qrURL, "url", "", "URL to encode as QR code (required)")
	_ = cmd.MarkFlagRequired("url")
	return cmd
}
