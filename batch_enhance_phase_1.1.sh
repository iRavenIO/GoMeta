#!/bin/bash

REPO="iRavenIO/GoMeta-HTTP"

# Task 1.1.2
gh issue edit 267 --repo "$REPO" --body "$(cat << 'EOF'
**Objective**: Setup feature branch phase-1/core-refactoring

**Priority Order**: 2 of 322 (Task 1.1.2)

**Effort**: <4 hours | **Priority**: P0 | **Size**: XS

**Dependencies**:
- None

---

## DESCRIPTION

Create and configure the `phase-1/core-refactoring` feature branch for all Phase 1 work. This branch will be the working branch for internal/* package creation and core/ refactoring.

---

## ACCEPTANCE CRITERIA

- [ ] Branch `phase-1/core-refactoring` created from `main`
- [ ] Branch pushed to remote origin
- [ ] Branch set as tracking branch locally
- [ ] Confirmed branch is visible on GitHub
- [ ] Team notified of branch availability

---

## SUCCESS METRICS

- Branch created successfully
- All team members can checkout the branch
- CI/CD pipeline recognizes the branch

---

## IMPLEMENTATION STEPS

```bash
# 1. Ensure main is up to date
git checkout main
git pull origin main

# 2. Create feature branch
git checkout -b phase-1/core-refactoring

# 3. Push to remote
git push -u origin phase-1/core-refactoring

# 4. Verify
git branch -vv
```

---

## TESTING REQUIREMENTS

- [ ] Branch exists locally: `git branch | grep phase-1`
- [ ] Branch exists remotely: `git ls-remote origin | grep phase-1`
- [ ] Can push/pull from branch

---

## TIME BREAKDOWN

- Create and push branch: 5 minutes
- Verify and test: 10 minutes  
- Team notification: 5 minutes
- **Total**: 20 minutes

---

## DEFINITION OF DONE

- [ ] Branch created and pushed
- [ ] Team can access branch
- [ ] Announced in Slack/team channel

**Phase**: Phase 1  
**Related**: MASTER_TASK_BREAKDOWN.md Task 1.1.2
EOF
)" 2>/dev/null && echo "✓ Task 1.1.2 enhanced" || echo "✗ Task 1.1.2 failed"

# Task 1.1.3
gh issue edit 268 --repo "$REPO" --body "$(cat << 'EOF'
**Objective**: Create internal/ directory structure

**Priority Order**: 3 of 322 (Task 1.1.3)

**Effort**: <4 hours | **Priority**: P0 | **Size**: XS

**Dependencies**:
- Task 1.1.2 (branch must exist)

---

## DESCRIPTION

Create all required `internal/*` subdirectories according to TARGET_DIRECTORY_STRUCTURE.md. This establishes the foundation for Phase 1 package migration.

---

## ACCEPTANCE CRITERIA

- [ ] All 8 internal/* directories created
- [ ] Directory structure matches TARGET_DIRECTORY_STRUCTURE.md
- [ ] Each directory has placeholder README.md
- [ ] Changes committed to phase-1/core-refactoring branch
- [ ] No files yet, just directory structure

---

## REQUIRED DIRECTORIES

```
internal/
├── runtime/      # Runtime orchestration
├── registry/     # Module registration  
├── pipeline/     # Pipeline execution
├── context/      # Context management
├── events/       # Event bus
├── config/       # Configuration system
├── dag/          # DAG dependency resolution
└── logger/       # Logging abstraction
```

---

## IMPLEMENTATION STEPS

```bash
cd /Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP

# Create all directories
mkdir -p internal/{runtime,registry,pipeline,context,events,config,dag,logger}

# Create placeholder READMEs
for dir in runtime registry pipeline context events config dag logger; do
  echo "# $dir" > internal/$dir/README.md
done

# Verify
tree internal/ -L 2

# Commit
git add internal/
git commit -m "feat: create internal/* directory structure for Phase 1"
git push origin phase-1/core-refactoring
```

---

## SUCCESS METRICS

- All 8 directories exist
- Directory structure verified with `tree` command
- Changes committed and pushed

---

## TESTING REQUIREMENTS

- [ ] `ls internal/` shows all 8 directories
- [ ] Each directory has README.md
- [ ] Git shows clean state after commit

---

## TIME BREAKDOWN

- Create directories: 5 minutes
- Create READMEs: 10 minutes
- Verify structure: 5 minutes
- Commit and push: 5 minutes
- **Total**: 25 minutes

---

## DEFINITION OF DONE

- [ ] All directories created
- [ ] Verified with tree/ls command
- [ ] Committed to phase-1 branch
- [ ] Pushed to remote

**Phase**: Phase 1  
**Related**: MASTER_TASK_BREAKDOWN.md Task 1.1.3
EOF
)" 2>/dev/null && echo "✓ Task 1.1.3 enhanced" || echo "✗ Task 1.1.3 failed"

echo ""
echo "Phase 1.1 enhancement complete! (3/6 tasks)"
echo "Continuing with remaining tasks..."

