There are two tasks. Both have to be done, in this repository, so that they work together. The rules in docs/ apply to everything new.

## Task 1

title: List items without tags
goal: The desk finds the items that nobody has tagged yet.
context: Tags were introduced late. Nobody knows which items still have none.
done when:
- `toolshed item list --untagged` lists only items without a tag, and can be combined with the other filters.
- `GET /api/v1/items?untagged=true` does the same; `false` lists only items that have a tag, any other value is refused like other wrong values.

## Task 2

title: Show the number of items per tag
goal: Before somebody invents a new tag, they see the ones in use.
context: There are "drill", "drills" and "drilling" today.
done when:
- `toolshed tags` prints every tag of items that are not retired with the number of items, the most used first, those with the same number by name.
- `GET /api/v1/tags` answers with the same as a list of `tag` and `items`.
