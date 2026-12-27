# Project tracking

Read before, during, and after each task.

GitHub holds the plan. Nothing is planned in repository files or only in a
conversation.

- **Issues** describe the work and when it is done.
- **Milestones** group issues by planned version. The number is a forecast: what changed decides it
  at the release, as [Versioning](release.md#versioning) explains.
- [**Roadmap #65**](https://github.com/3nderXP/elo/issues/65) explains the order.
- [**Project board**](https://github.com/users/3nderXP/projects/2) shows the state of
  each issue: `Backlog`, `Ready`, `In progress`, `In review`, `Done`.

The board tracks issues, not pull requests, so work appears there once.

Only collaborators can set labels. For everybody else, the forms in
`.github/ISSUE_TEMPLATE` ask for the area and the system, and `labels.yml` turns the
answers into labels. It also gives a pull request the labels of the files that it changes, from
`.github/labeler.yml`. An option of a form and its line in `labels.yml` change together.

### Moving an issue on the board

```bash
gh project item-add 2 --owner 3nderXP --url https://github.com/3nderXP/elo/issues/<number>
gh project item-list 2 --owner 3nderXP --limit 200 --format json   # the id of each item
gh project item-edit --id <item> --project-id PVT_kwHOA2TgR84Bw6gn \
  --field-id PVTSSF_lAHOA2TgR84Bw6gnzhu05S0 --single-select-option-id <state>
```

| State | Id |
| --- | --- |
| Backlog | `d62fe1fb` |
| Ready | `2a3b0db3` |
| In progress | `a4b25607` |
| In review | `b57dcc9f` |
| Done | `87b8be37` |

## Before starting

Every person and every LLM MUST check GitHub before each task, even a small one:

```bash
gh pr list
gh issue list --limit 200
gh issue list --state all --search "<words about the task>"
gh project item-list 2 --owner 3nderXP --limit 200
```

1. Look for an issue or pull request that already covers the task, including closed
   ones: the work may be done, or rejected for a recorded reason.
2. Read the whole issue, its comments, and the issues it mentions.
3. If none exists, create one with a "Why", a "Done when" checklist, labels, and a
   milestone. Add it to the board and to the roadmap.
4. Assign the issue and move it to `In progress`.

A small correction found during a review needs no issue; its pull request explains
it.

## While working

Check again when the scope changes, before opening the pull request, and when
returning to a task after a pause. Others may have changed the plan.

- Compare the work with the "Done when" list and tick what is finished.
- Record a decision or a change of scope in the issue, not only in a conversation.
- Work that is found but does not belong to the task becomes its own issue, or a
  new item in an existing one. Do not leave it only in a comment or a `TODO`.
- Move the issue to `In review` when its pull request opens.

## After finishing

- After the merge, confirm that the issue is closed and move it to `Done`. An issue
  with items left stays open and in `In progress`.
- Tick it in the roadmap.
- Update open issues that the change affects.
- Read the board again to choose the next task: finish `In progress` first, then
  take `Ready`, in milestone order.

If GitHub is unavailable, say so instead of assuming that nothing exists.
