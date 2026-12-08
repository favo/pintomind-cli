package commands

import (
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

// Category is one of the account's categories (Kategorier). Screens, channels, posts, themes and
// resources carry them as category_ids.
type Category struct {
	ID          int      `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Color       string   `json:"color"`
	Scopes      []string `json:"scopes"`
	UsageCount  int      `json:"usage_count"`
}

type CategoriesResponse struct {
	Total      int         `json:"total"`
	Pagination *Pagination `json:"pagination,omitempty"`
	Items      []Category  `json:"items"`
}

func NewCategoriesCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "categories",
		Short: "Manage the account's categories (set them on screens, channels, posts, themes and resources)",
	}
	cmd.AddCommand(newCategoriesListCmd())
	cmd.AddCommand(newCategoriesShowCmd())
	cmd.AddCommand(newCategoriesCreateCmd())
	cmd.AddCommand(newCategoriesUpdateCmd())
	cmd.AddCommand(newCategoriesDeleteCmd())
	cmd.AddCommand(newSchemaSubCmd(map[string]string{"category": "category"}))
	return cmd
}

func newCategoriesListCmd() *cobra.Command {
	var sortBy string

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List categories, by name",
		RunE: func(cmd *cobra.Command, _ []string) error {
			a := app(cmd)
			q := url.Values{}
			setStringIf(q, "sort_by", sortBy)
			applyPagination(cmd, q)

			var resp CategoriesResponse
			if err := a.Client.Get("/categories", q, &resp); err != nil {
				return err
			}

			if a.JSONOutput {
				printResponseJSON(a, resp)
				return nil
			}

			printTotal(resp.Total, resp.Pagination)
			rows := make([][]string, len(resp.Items))
			for i, c := range resp.Items {
				rows[i] = []string{strconv.Itoa(c.ID), c.Name, c.Color, strings.Join(c.Scopes, ","), strconv.Itoa(c.UsageCount)}
			}
			printTable(cmd, []string{"ID", "NAME", "COLOR", "CAN BE USED ON", "USED"}, rows)
			return nil
		},
	}
	cmd.Flags().StringVar(&sortBy, "sort-by", "", "Sort field: name, created_at, updated_at (e.g. name, updated_at:desc)")
	addPaginationFlags(cmd, 200)
	return cmd
}

func newCategoriesShowCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "show <id>",
		Short: "Show a category",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return getJSON(cmd, "/categories/"+args[0], nil)
		},
	}
}

// categoryFlags are the fields create and update share.
type categoryFlags struct {
	name, description, color string
	scopes                   []string
}

func (f *categoryFlags) add(cmd *cobra.Command) {
	cmd.Flags().StringVar(&f.name, "name", "", "Name, unique in the account")
	cmd.Flags().StringVar(&f.description, "description", "", "What the category is for")
	cmd.Flags().StringVar(&f.color, "color", "", "blue, grey, yellow, red, green, orange, purple, cyan, pink or a hex colour (#3366FF)")
	cmd.Flags().StringSliceVar(&f.scopes, "scopes", nil, "What it can be set on: screens, channels, posts, themes, resources (comma-separated; default all)")
}

func (f *categoryFlags) body(cmd *cobra.Command) map[string]any {
	category := map[string]any{}
	setIfChanged(cmd, category, "name", "name", f.name)
	setIfChanged(cmd, category, "description", "description", f.description)
	setIfChanged(cmd, category, "color", "color", f.color)
	setIfChanged(cmd, category, "scopes", "scopes", f.scopes)
	return category
}

func newCategoriesCreateCmd() *cobra.Command {
	var f categoryFlags

	cmd := &cobra.Command{
		Use:   "create --name <name>",
		Short: "Create a category (account owners and admins)",
		Example: `  pintomind categories create --name "Staff" --color blue
  pintomind categories create --name "Building A" --scopes screens,channels`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return sendJSON(cmd, "POST", "/categories", map[string]any{"category": f.body(cmd)})
		},
	}
	f.add(cmd)
	_ = cmd.MarkFlagRequired("name")
	return cmd
}

func newCategoriesUpdateCmd() *cobra.Command {
	var f categoryFlags

	cmd := &cobra.Command{
		Use:   "update <id>",
		Short: "Update a category; narrowing --scopes leaves it on what already has it",
		Example: `  pintomind categories update 12 --name "Staff room" --color "#3366FF"
  pintomind categories update 12 --scopes posts,channels`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			category := f.body(cmd)
			if len(category) == 0 {
				return errors.New("provide at least one field to update")
			}
			return sendJSON(cmd, "PATCH", "/categories/"+args[0], map[string]any{"category": category})
		},
	}
	f.add(cmd)
	return cmd
}

func newCategoriesDeleteCmd() *cobra.Command {
	var force bool

	cmd := &cobra.Command{
		Use:   "delete <id>",
		Short: "Delete a category; the screens, channels, posts, themes and resources that had it stay",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if ok, err := confirmAction(fmt.Sprintf("Delete category %s? It is removed from everything that has it.", args[0]), force); !ok {
				return err
			}
			return runDelete(cmd, "/categories/"+args[0], "category "+args[0])
		},
	}
	cmd.Flags().BoolVar(&force, "force", false, "Skip confirmation prompt")
	return cmd
}

// addCategoryIDsFlag adds --category-ids to an update command; setCategoryIDs puts the ids in the
// body when the flag is given. An empty value clears the categories.
func addCategoryIDsFlag(cmd *cobra.Command, ids *string) {
	cmd.Flags().StringVar(ids, "category-ids", "", "Replace the categories with these ids from pintomind categories list (comma-separated; \"\" clears)")
}

func setCategoryIDs(cmd *cobra.Command, body map[string]any, ids string) error {
	if !cmd.Flags().Changed("category-ids") {
		return nil
	}
	list := []int{}
	for _, part := range strings.Split(ids, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		id, err := strconv.Atoi(part)
		if err != nil {
			return fmt.Errorf("--category-ids: %q is not a category id", part)
		}
		list = append(list, id)
	}
	body["category_ids"] = list
	return nil
}

// addCategoryFilterFlag adds --category to a list command: only records with any of these categories.
func addCategoryFilterFlag(cmd *cobra.Command, ids *string) {
	cmd.Flags().StringVar(ids, "category", "", "Only those with any of these category ids (comma-separated)")
}
