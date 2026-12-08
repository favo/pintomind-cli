# Categories

The account's own categories (Kategorier) for sorting screens, channels, posts, themes and
resources, for example "Staff" or one per building. Lists and the channel menu on the web can be
grouped by them.

## Categories

```bash
pintomind categories list                          # by name: id, colour, what it can be used on, how much has it
pintomind categories show <id>
pintomind categories create --name "Staff" --color blue
pintomind categories create --name "Building A" --scopes screens,channels   # default: all five
pintomind categories update <id> --name "Staff room" --color "#3366FF"
pintomind categories update <id> --scopes posts,channels   # removed from screens, themes and resources that had it
pintomind categories delete <id>                   # removed from everything that has it; those stay
pintomind categories schema category               # JSON Schema of the create/update body
```

- Reading needs `categories:read`. Creating, changing and deleting need `categories:write` /
  `categories:delete` and a user who is account owner or admin.
- `--color`: blue, grey, yellow, red, green, orange, purple, cyan, pink, or a hex colour.
- `--scopes`: screens, channels, posts, themes, resources. An unknown word answers 422.
- Names are unique in the account, case ignored.

## Setting categories

Screens, channels, posts, themes and resources have `category_ids`. Sending it replaces the
categories; each id must come from `categories list` and be scoped to that kind of record (or
already be on it). Only on the account's own records.

```bash
pintomind channels update <id> --category-ids 12,15
pintomind screens update <id> --category-ids 12
pintomind posts update <id> --category-ids 12,15
pintomind posts update <id> --category-ids ""        # clears them
pintomind themes update <id> --data '{"category_ids": [12]}'
pintomind resources update <id> --data '{"category_ids": [12]}'
```

## Filtering on categories

```bash
pintomind posts list --category 12,15        # posts with any of these categories
pintomind channels list --category 12
pintomind screens list --category 12
```
