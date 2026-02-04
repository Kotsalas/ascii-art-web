# Lesson 07: Git Workflow and Commit Conventions

## Why Multiple Commits?

We made 5 commits instead of 1 big commit:

```
c2526f4 docs: add README with usage and algorithm details
17cfd9b test: reorganize tests and add validation tests
5943a68 feat: add error and warning display containers
d33373d feat: add HTTP validation and query param state management
99d37fc refactor: move cmd package to internal with error handling
```

### Benefits of Atomic Commits

1. **Easier Code Review**
   ```
   "Review this 500-line commit" 😱
   vs
   "Review these 5 commits of ~100 lines each" 😊
   ```

2. **Easier Debugging**
   ```bash
   # Find which commit introduced a bug
   git bisect start
   git bisect bad HEAD
   git bisect good v1.0
   # Git binary searches through commits
   ```

3. **Easier Reverting**
   ```bash
   # Revert just the validation changes
   git revert d33373d

   # vs reverting everything and re-doing parts
   ```

4. **Clear History**
   ```bash
   git log --oneline
   # Each commit tells a story
   ```

---

## Commit Message Conventions

We used **Conventional Commits** format:

```
<type>: <description>

[optional body]

[optional footer]
```

### Types

| Type | Usage |
|------|-------|
| `feat` | New feature |
| `fix` | Bug fix |
| `refactor` | Code restructuring (no behavior change) |
| `docs` | Documentation only |
| `test` | Adding/fixing tests |
| `style` | Formatting (no code change) |
| `chore` | Maintenance (deps, configs) |
| `perf` | Performance improvement |

### Examples from Our Project

```
refactor: move cmd package to internal with error handling
^^^^^^^^  ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
type      description

- Rename cmd/ to internal/ for package encapsulation
- Change ReadFile to return ([]string, error) instead of panic
- Change GenerateResult to return (string, string, error)
^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
body: bullet points explaining what changed
```

---

## Our Commit Strategy

### Commit 1: Core Refactor
```
refactor: move cmd package to internal with error handling
```
**What:** Package rename + error handling changes
**Why grouped:** These are related structural changes

### Commit 2: HTTP Validation
```
feat: add HTTP validation and query param state management
```
**What:** main.go changes for validation and state
**Why separate:** This is new functionality (feature)

### Commit 3: UI Changes
```
feat: add error and warning display containers
```
**What:** Template + CSS changes
**Why separate:** Frontend changes distinct from backend

### Commit 4: Test Reorganization
```
test: reorganize tests and add validation tests
```
**What:** Move and update tests
**Why separate:** Test changes don't affect production code

### Commit 5: Documentation
```
docs: add README with usage and algorithm details
```
**What:** README file
**Why separate:** Documentation is independent

---

## Git Commands Used

### Staging Specific Files
```bash
# Stage specific files
git add internal/

# Stage deleted files
git add cmd/ascii.go cmd/filter.go ...

# Stage everything (be careful!)
git add .
```

### Creating Commits
```bash
# Simple commit
git commit -m "message"

# Multi-line commit message
git commit -m "$(cat <<'EOF'
feat: add error and warning display containers

- Add error container with red styling
- Add warning container with yellow styling
- Update template to display Error and Warning fields
EOF
)"
```

### Checking Status
```bash
# Short status
git status --short

# Output:
# M  main.go           # Modified, staged
#  M static/styles.css # Modified, not staged
# ?? new-file.txt      # Untracked
# D  deleted.go        # Deleted
```

### Viewing History
```bash
# One line per commit
git log --oneline -5

# Detailed with stats
git log --stat -3

# Graph view
git log --oneline --graph --all
```

---

## Branching Strategy

We worked on a feature branch:

```
main (stable)
  │
  └── dev-lpapanthy (feature branch)
        │
        ├── 99d37fc refactor: move cmd package...
        ├── d33373d feat: add HTTP validation...
        ├── 5943a68 feat: add error and warning...
        ├── 17cfd9b test: reorganize tests...
        └── c2526f4 docs: add README...
```

### Why Feature Branches?

1. **Isolation:** Changes don't affect main until ready
2. **Review:** Can review all commits before merging
3. **Revert:** Easy to delete branch if approach is wrong
4. **Parallel work:** Multiple features can develop simultaneously

---

## Pushing to Remote

```bash
# First push (set upstream)
git push -u origin dev-lpapanthy

# Subsequent pushes
git push

# Force push (dangerous!)
git push --force  # Overwrites remote history
```

### What `-u` Does

Sets the **upstream tracking branch**:

```bash
git push -u origin dev-lpapanthy
# Now 'git push' and 'git pull' know where to go
```

---

## Common Workflows

### Making a Fix
```bash
# 1. Create branch
git checkout -b fix/validation-bug

# 2. Make changes
# ... edit files ...

# 3. Stage and commit
git add main.go
git commit -m "fix: handle empty banner selection"

# 4. Push
git push -u origin fix/validation-bug

# 5. Create Pull Request (on GitHub)
```

### Updating from Main
```bash
# On your feature branch
git fetch origin
git rebase origin/main

# Or merge
git merge origin/main
```

---

## .gitignore

We excluded certain files:

```
# Not committed:
.claude/       # Local IDE/tool config
CLAUDE.md      # Local instructions
SPEC.md        # Implementation spec (internal)
```

These are local development files that shouldn't be in the repository.

---

## Best Practices

### DO
- Write clear commit messages
- Make atomic commits (one logical change)
- Test before committing
- Review your diff before committing (`git diff --staged`)

### DON'T
- Commit broken code
- Make huge commits
- Use vague messages ("fix stuff", "updates")
- Commit sensitive data (passwords, keys)

---

## Exercise

1. Run `git log --oneline` and identify the type of each commit.

2. Use `git show <commit-hash>` to see what changed in each commit.

3. Create a new branch, make a change, commit it with proper message format, then push it.

4. Practice `git revert <commit>` on a test branch to see how it works.
