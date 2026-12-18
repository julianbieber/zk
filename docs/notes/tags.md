# Tags

Tags are a useful way to organize and filter your notes with `zk`, which
supports most syntaxes:

- `#hashtags`
- `:colon:separated:tags:` ([opt-in](note-format.md))
- Bear's `#multi-word tags#` ([opt-in](note-format.md))
- YAML frontmatter (`tags` and `keywords` keys).

You can filter your notes by their tags using the `--tag` option, as
demonstrated in [Searching and filtering notes](note-filtering.md).

```sh
$ zk list --tag "inbox OR todo, NOT done"
```

## Tagging to-dos

Tags written on the line of a to-do belong to that to-do. Any of the inline
syntaxes above which is enabled in your notebook works.

```markdown
- [ ] Call the bank #work #urgent
- [ ] Water the plants #home
```

List the open to-dos having a given tag with `zk todo --tag`, which supports the
same queries as [`zk list --tag`](note-filtering.md).

```sh
$ zk todo --tag work
$ zk todo --tag "work, urgent"
$ zk todo --tag "home OR work"
$ zk todo --tag "NOT work"
```

Only the tags of the to-do itself are considered. A to-do does not inherit the
tags found in the YAML frontmatter or elsewhere in its note.

## Listing tags

You can list all the tags found in your notebook using `zk tag list`.

The following variables are available in the templates used when formatting
tags, for example with `zk tag list --format <template>`.

| Variable     | Type   | Description                                    |
| ------------ | ------ | ---------------------------------------------- |
| `id`         | int    | Unique ID of this tag in the Notebook database |
| `name`       | string | Name of the tag                                |
| `note-count` | int    | Number of notes attached to this tag           |
