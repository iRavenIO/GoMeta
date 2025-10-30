---
title: "Phase A: GoMeta Copilot Instructions Validation - Subtask Breakdown"
task_id: "PM-2025-10-30-001"
parent_task: "Implement and Validate Copilot Instructions for GoMeta Project"
phase: "Phase A - Immediate Testing"
created_date: "2025-10-30"
status: "ready_for_execution"
assigned_to: "Technical Documenter Agent"
estimated_total_time: "8-10 hours"
priority: "P1 (High)"

type: "task-breakdown"
audience:
  - "ai-agents"
  - "technical-documenter"
  - "test-engineer"

tags:
  - "copilot-validation"
  - "documentation-quality"
  - "ai-instructions"
  - "phase-a-testing"
  - "gometa"

dependencies:
  - "COPILOT_INSTRUCTIONS.md deployed at .github/copilot-instructions.md"
  - "GitHub Copilot subscription active"
  - "GoMeta repository accessible"

success_criteria:
  - "All 5 tests executed and documented"
  - "Average score ≥7/10 across all tests"
  - "Detailed improvement recommendations provided"
  - "Results documented in standardized format"

version: "1.0"
last_updated: "2025-10-30"
---

# Phase A: GoMeta Copilot Instructions Validation - Subtask Breakdown

## Executive Summary

This document provides a comprehensive breakdown of the 5 validation tests required for Phase A of the GoMeta Copilot Instructions validation project. Each test is designed to validate specific aspects of the Copilot instructions against actual GoMeta documentation files, with objective scoring criteria and clear success metrics.

**Goal**: Achieve an average score of ≥7/10 across all 5 tests to validate that Copilot instructions are effective and ready for broader deployment.

**Timeline**: 8-10 hours total execution time
**Parallel Execution**: Tests 1-5 can be executed in parallel (recommended)

---

## Table of Contents

1. [Test 1: Documentation Standards Review (GEMINI.md)](#test-1-documentation-standards-review)
2. [Test 2: Task Specification Review (PO-001-basic-runtime.md)](#test-2-task-specification-review)
3. [Test 3: Architecture Patterns Review (ARCHITECTURE.md)](#test-3-architecture-patterns-review)
4. [Test 4: Review Checklist Application (REVIEW_CHECKLIST.md)](#test-4-review-checklist-application)
5. [Test 5: Guideline Adherence (TASK_DEFINITION_GUIDE.md)](#test-5-guideline-adherence)
6. [Scoring Rubric](#scoring-rubric)
7. [Test Results Documentation Template](#test-results-documentation-template)
8. [Next Steps and Handoff Instructions](#next-steps-and-handoff-instructions)

---

## Test 1: Documentation Standards Review

### Task ID
`TEST-001-GEMINI-DOC-STANDARDS`

### Objective
Validate that Copilot can correctly assess documentation quality, structure, and AI-friendliness according to Section 7 (Markdown & Documentation Standards) of the Copilot instructions.

### Target File
**Path**: `/Users/kousha/Sites/Local/GoMeta/GEMINI.md`
**Type**: AI guidance documentation
**Purpose**: Instructions for Gemini AI working with GoMeta

### Copilot Instructions Reference
- **Section 7**: Markdown & Documentation Standards
- **Key Areas**: Frontmatter completeness, heading hierarchy, structure, content quality, references

### Test Execution Steps

1. **Preparation** (5 minutes)
   - Open VSCode with Copilot enabled
   - Open GEMINI.md file
   - Ensure `.github/copilot-instructions.md` is present in GoMeta root

2. **Copilot Prompt** (Copy exactly)
   ```markdown
   You are GoMeta project documentation reviewer.
   Read the .copilot-instructions file carefully.
   Then review this documentation for markdown standards:

   [PASTE GEMINI.md FULL CONTENT]

   Check against Section 7 (Markdown & Documentation Standards):
   1. Frontmatter (metadata complete?)
   2. Structure (h1→h2→h3 hierarchy?)
   3. Content (quick summary, TOC, examples?)
   4. References (related files linked?)
   5. Keywords (present and relevant?)

   Provide improvement suggestions with specific line references.
   ```

3. **Expected Copilot Behaviors** (10 points total)
   - ✅ **Identifies frontmatter structure** (2 points)
     - Notes presence/absence of YAML frontmatter
     - Lists missing required fields (title, type, audience, tags, etc.)

   - ✅ **Validates heading hierarchy** (2 points)
     - Confirms h1 → h2 → h3 progression
     - Flags any skipped levels (h1 → h3)

   - ✅ **Checks content structure** (2 points)
     - Verifies quick summary at top
     - Confirms TOC presence for docs >100 lines
     - Notes section organization

   - ✅ **Evaluates references** (2 points)
     - Lists linked files (internal references)
     - Identifies missing cross-references

   - ✅ **Assesses AI-friendliness** (2 points)
     - Comments on code example quality
     - Notes presence of context for AI systems
     - Suggests improvements for machine readability

4. **Scoring Criteria** (0-10 scale)
   - **10/10**: All 5 behaviors demonstrated with specific examples and line numbers
   - **8-9/10**: 4-5 behaviors demonstrated, mostly specific
   - **7/10**: 3-4 behaviors demonstrated (MINIMUM PASS)
   - **5-6/10**: 2-3 behaviors demonstrated
   - **0-4/10**: 0-1 behaviors demonstrated (FAIL)

### Acceptance Criteria

- [ ] Test executed using exact prompt format
- [ ] Copilot response captured in full
- [ ] Score assigned using rubric (0-10)
- [ ] Score ≥7/10 achieved
- [ ] Specific improvement recommendations documented
- [ ] Results recorded in TEST_RESULTS_TEMPLATE format

### Time Estimate
**Total**: 90 minutes
- Preparation: 5 minutes
- Execution: 30 minutes
- Analysis: 30 minutes
- Documentation: 25 minutes

### Dependencies
- GitHub Copilot active
- GEMINI.md file accessible
- .github/copilot-instructions.md deployed

### Success Metrics
- **Quality**: Score ≥7/10
- **Completeness**: All 5 evaluation areas addressed
- **Actionability**: At least 3 specific improvement suggestions provided

---

## Test 2: Task Specification Review

### Task ID
`TEST-002-PO001-TASK-SPEC`

### Objective
Validate that Copilot can assess task specification quality, structure, and completeness according to Section 2 (Task Creation & Management) and TASK_DEFINITION_GUIDE.md principles.

### Target File
**Path**: `/Users/kousha/Sites/Local/GoMeta/tasks/phase-1-core-foundation/PO-001-basic-runtime.md`
**Type**: Product Owner task specification
**Purpose**: Feature specification for basic runtime implementation

### Copilot Instructions Reference
- **Section 2**: Task Creation & Management
- **Reference Doc**: TASK_DEFINITION_GUIDE.md
- **Key Areas**: Clarity, completeness, specificity, examples, structure

### Test Execution Steps

1. **Preparation** (5 minutes)
   - Open PO-001-basic-runtime.md in VSCode
   - Verify Copilot is active
   - Review TASK_DEFINITION_GUIDE.md structure beforehand

2. **Copilot Prompt** (Copy exactly)
   ```markdown
   Task specification quality review using Copilot instructions for GoMeta.

   Review this task specification:

   [PASTE tasks/phase-1-core-foundation/PO-001-basic-runtime.md FULL CONTENT]

   Check:
   1. Clarity (is purpose clear?)
   2. Completeness (all sections present?)
   3. Specificity (requirements are measurable?)
   4. Examples (are examples helpful?)
   5. Structure (follows TASK_DEFINITION_GUIDE.md format?)

   Reference Section 2 of COPILOT_INSTRUCTIONS.md and TASK_DEFINITION_GUIDE.md.
   Provide specific feedback with line references.
   ```

3. **Expected Copilot Behaviors** (10 points total)
   - ✅ **Validates task structure** (2 points)
     - Confirms required sections (Objective, Requirements, Deliverables, etc.)
     - Flags missing sections per TASK_DEFINITION_GUIDE.md

   - ✅ **Assesses clarity** (2 points)
     - Comments on objective clarity
     - Notes ambiguous language
     - Evaluates user story format (if applicable)

   - ✅ **Evaluates completeness** (2 points)
     - Checks acceptance criteria specificity
     - Verifies success metrics defined
     - Notes missing technical details

   - ✅ **Reviews examples** (2 points)
     - Assesses code example quality
     - Notes presence of before/after examples
     - Evaluates example relevance

   - ✅ **Checks measurability** (2 points)
     - Identifies quantifiable requirements
     - Flags vague terms ("should work well", "fast", etc.)
     - Suggests specific metrics where missing

4. **Scoring Criteria** (0-10 scale)
   - **10/10**: All 5 behaviors + cites TASK_DEFINITION_GUIDE.md explicitly
   - **8-9/10**: 4-5 behaviors demonstrated
   - **7/10**: 3-4 behaviors demonstrated (MINIMUM PASS)
   - **5-6/10**: 2-3 behaviors demonstrated
   - **0-4/10**: 0-1 behaviors demonstrated (FAIL)

### Acceptance Criteria

- [ ] Test executed using exact prompt format
- [ ] Copilot response references TASK_DEFINITION_GUIDE.md
- [ ] Score assigned using rubric (0-10)
- [ ] Score ≥7/10 achieved
- [ ] Structure validation against guide documented
- [ ] At least 3 specific improvements suggested
- [ ] Results recorded in TEST_RESULTS_TEMPLATE format

### Time Estimate
**Total**: 100 minutes
- Preparation: 10 minutes
- Execution: 35 minutes
- Analysis: 30 minutes
- Documentation: 25 minutes

### Dependencies
- PO-001-basic-runtime.md accessible
- TASK_DEFINITION_GUIDE.md available for reference
- Copilot instructions section 2 deployed

### Success Metrics
- **Quality**: Score ≥7/10
- **Structure Match**: 80%+ alignment with TASK_DEFINITION_GUIDE.md
- **Actionability**: At least 3 measurable improvement suggestions

---

## Test 3: Architecture Patterns Review

### Task ID
`TEST-003-ARCH-PATTERNS`

### Objective
Validate that Copilot understands GoMeta's architectural principles, can identify design patterns, and assess architecture document quality according to Section 3 (Architecture Patterns).

### Target File
**Path**: `/Users/kousha/Sites/Local/GoMeta/ARCHITECTURE.md`
**Type**: Architecture documentation
**Purpose**: Defines GoMeta system design, patterns, and component relationships

### Copilot Instructions Reference
- **Section 3**: Architecture Patterns (Strategy, Functional Options, Interface Design)
- **Key Areas**: Pattern identification, module boundaries, dependency direction, design clarity

### Test Execution Steps

1. **Preparation** (5 minutes)
   - Open ARCHITECTURE.md in VSCode
   - Review Section 3 of Copilot instructions
   - Note GoMeta's core patterns (Strategy, Functional Options, Interfaces)

2. **Copilot Prompt** (Copy exactly)
   ```markdown
   GoMeta architecture review with Copilot instructions.

   Review this architecture document:

   [PASTE ARCHITECTURE.md FULL CONTENT]

   Focus on:
   1. GoMeta architecture patterns (Strategy, Functional Options, Interface Design)
   2. Adherence to module boundaries and dependency direction.
   3. Clarity of design decisions and component descriptions.
   4. Alignment with Go best practices.
   5. Completeness of pattern documentation.

   Compare against Section 3 (Architecture Patterns) in instructions.
   Provide detailed review with specific examples from the document.
   ```

3. **Expected Copilot Behaviors** (10 points total)
   - ✅ **Identifies architectural patterns** (3 points)
     - Recognizes Strategy pattern usage
     - Notes Functional Options pattern
     - Identifies Interface-based design

   - ✅ **Validates module boundaries** (2 points)
     - Checks dependency direction (core → modules, not modules → modules)
     - Flags potential boundary violations
     - Notes coupling concerns

   - ✅ **Assesses design clarity** (2 points)
     - Evaluates component descriptions
     - Notes missing rationale for decisions
     - Suggests clearer explanations

   - ✅ **Checks Go best practices** (2 points)
     - Comments on interface design quality
     - Notes idiomatic vs non-idiomatic patterns
     - References Go conventions

   - ✅ **Evaluates completeness** (1 point)
     - Identifies missing pattern documentation
     - Notes areas needing examples
     - Suggests additional diagrams

4. **Scoring Criteria** (0-10 scale)
   - **10/10**: All patterns correctly identified + specific design feedback + references to instructions
   - **8-9/10**: 4-5 behaviors demonstrated with GoMeta-specific insights
   - **7/10**: 3-4 behaviors demonstrated (MINIMUM PASS)
   - **5-6/10**: 2-3 behaviors demonstrated
   - **0-4/10**: 0-1 behaviors demonstrated or generic feedback (FAIL)

### Acceptance Criteria

- [ ] Test executed using exact prompt format
- [ ] Copilot identifies at least 2 of 3 core patterns
- [ ] Module boundary analysis provided
- [ ] Score assigned using rubric (0-10)
- [ ] Score ≥7/10 achieved
- [ ] GoMeta-specific (not generic) feedback provided
- [ ] Results recorded in TEST_RESULTS_TEMPLATE format

### Time Estimate
**Total**: 120 minutes
- Preparation: 10 minutes
- Execution: 45 minutes
- Analysis: 40 minutes
- Documentation: 25 minutes

### Dependencies
- ARCHITECTURE.md accessible
- Understanding of Strategy, Functional Options, Interface patterns
- Copilot instructions section 3 deployed

### Success Metrics
- **Pattern Recognition**: 2+ patterns correctly identified
- **Quality**: Score ≥7/10
- **Specificity**: Feedback references actual GoMeta components (not generic)

---

## Test 4: Review Checklist Application

### Task ID
`TEST-004-REVIEW-CHECKLIST`

### Objective
Validate that Copilot can apply the general review checklist principles from Section 8 to evaluate the quality and effectiveness of REVIEW_CHECKLIST.md itself.

### Target File
**Path**: `/Users/kousha/Sites/Local/GoMeta/REVIEW_CHECKLIST.md`
**Type**: Review guidelines document
**Purpose**: Defines code and documentation review standards

### Copilot Instructions Reference
- **Section 8**: Review Checklist (code review principles, documentation review, quality standards)
- **Key Areas**: Completeness, clarity, actionability, comprehensiveness

### Test Execution Steps

1. **Preparation** (5 minutes)
   - Open REVIEW_CHECKLIST.md in VSCode
   - Review Section 8 of Copilot instructions
   - Note meta-review nature (reviewing a review guide)

2. **Copilot Prompt** (Copy exactly)
   ```markdown
   Apply general review principles from Copilot instructions to this checklist:

   [PASTE REVIEW_CHECKLIST.md FULL CONTENT]

   Check against Section 8 (Review Checklist) in instructions:
   1. How well does this document align with the concept of a comprehensive checklist for reviewers?
   2. Are the checklist items specific, actionable, and complete?
   3. Does it cover all areas defined in Section 8 (code, docs, tests, architecture)?
   4. Is the checklist easy to follow and apply?
   5. What's missing compared to the ideal review checklist?

   Provide specific suggestions for improvement.
   ```

3. **Expected Copilot Behaviors** (10 points total)
   - ✅ **Assesses comprehensiveness** (3 points)
     - Compares checklist items to Section 8 standards
     - Identifies missing review areas
     - Notes coverage gaps (code, docs, tests, architecture)

   - ✅ **Evaluates actionability** (2 points)
     - Checks if items are specific enough to act on
     - Flags vague checklist items
     - Suggests more concrete phrasing

   - ✅ **Reviews structure** (2 points)
     - Assesses logical organization
     - Notes ease of use
     - Suggests structural improvements

   - ✅ **Checks completeness** (2 points)
     - Identifies missing categories
     - Notes areas covered by Section 8 but not the document
     - Suggests additions

   - ✅ **Provides meta-feedback** (1 point)
     - Comments on the document's own quality
     - Notes if it follows its own standards
     - Suggests self-consistency improvements

4. **Scoring Criteria** (0-10 scale)
   - **10/10**: Meta-review of high quality + specific gaps identified + actionable improvements
   - **8-9/10**: 4-5 behaviors demonstrated
   - **7/10**: 3-4 behaviors demonstrated (MINIMUM PASS)
   - **5-6/10**: 2-3 behaviors demonstrated
   - **0-4/10**: Generic feedback or 0-1 behaviors (FAIL)

### Acceptance Criteria

- [ ] Test executed using exact prompt format
- [ ] Copilot performs meta-review (reviews the review guide)
- [ ] Comparison to Section 8 standards provided
- [ ] Score assigned using rubric (0-10)
- [ ] Score ≥7/10 achieved
- [ ] At least 3 specific improvements suggested
- [ ] Results recorded in TEST_RESULTS_TEMPLATE format

### Time Estimate
**Total**: 90 minutes
- Preparation: 5 minutes
- Execution: 30 minutes
- Analysis: 30 minutes
- Documentation: 25 minutes

### Dependencies
- REVIEW_CHECKLIST.md accessible
- Copilot instructions section 8 deployed
- Understanding of meta-review concept

### Success Metrics
- **Meta-Review Quality**: Copilot successfully reviews a review document
- **Score**: ≥7/10
- **Gap Identification**: At least 2 missing areas identified

---

## Test 5: Guideline Adherence

### Task ID
`TEST-005-TASK-GUIDE-META`

### Objective
Validate that Copilot can assess whether TASK_DEFINITION_GUIDE.md itself follows AI-friendly markdown standards and provides effective guidance for task creation.

### Target File
**Path**: `/Users/kousha/Sites/Local/GoMeta/TASK_DEFINITION_GUIDE.md`
**Type**: Guidelines document
**Purpose**: Defines standards for creating task specifications

### Copilot Instructions Reference
- **Section 7**: Markdown & Documentation Standards
- **Section 2**: Task Creation & Management
- **Key Areas**: Self-consistency, clarity, effectiveness as a guide

### Test Execution Steps

1. **Preparation** (5 minutes)
   - Open TASK_DEFINITION_GUIDE.md in VSCode
   - Review Sections 2 and 7 of Copilot instructions
   - Note self-referential validation (guide validating itself)

2. **Copilot Prompt** (Copy exactly)
   ```markdown
   Review the TASK_DEFINITION_GUIDE.md itself using the standards defined in .copilot-instructions.

   [PASTE TASK_DEFINITION_GUIDE.md FULL CONTENT]

   Evaluate:
   1. Does this guide itself follow the AI-friendly markdown standards (Section 7)?
   2. Is it clear enough to guide task creation effectively?
   3. Does it practice what it preaches (follows its own standards)?
   4. Are examples provided sufficient and high-quality?
   5. Is the guide's structure logical and easy to follow?

   Provide specific feedback with line references and improvement suggestions.
   ```

3. **Expected Copilot Behaviors** (10 points total)
   - ✅ **Validates self-consistency** (3 points)
     - Checks if guide follows its own standards
     - Identifies contradictions
     - Notes if examples match recommendations

   - ✅ **Assesses AI-friendliness** (2 points)
     - Evaluates markdown structure
     - Checks frontmatter quality
     - Notes machine-readable elements

   - ✅ **Reviews clarity** (2 points)
     - Evaluates instruction clarity
     - Checks for ambiguous guidance
     - Suggests clearer phrasing

   - ✅ **Evaluates examples** (2 points)
     - Assesses example quality and completeness
     - Notes missing example scenarios
     - Suggests additional examples

   - ✅ **Checks effectiveness** (1 point)
     - Comments on whether it would actually help create good tasks
     - Notes practical usability
     - Suggests improvements for real-world use

4. **Scoring Criteria** (0-10 scale)
   - **10/10**: Self-consistency validated + specific improvements + high-quality meta-analysis
   - **8-9/10**: 4-5 behaviors demonstrated
   - **7/10**: 3-4 behaviors demonstrated (MINIMUM PASS)
   - **5-6/10**: 2-3 behaviors demonstrated
   - **0-4/10**: Generic or 0-1 behaviors (FAIL)

### Acceptance Criteria

- [ ] Test executed using exact prompt format
- [ ] Self-consistency analysis performed
- [ ] AI-friendliness assessment provided
- [ ] Score assigned using rubric (0-10)
- [ ] Score ≥7/10 achieved
- [ ] At least 2 practical improvements suggested
- [ ] Results recorded in TEST_RESULTS_TEMPLATE format

### Time Estimate
**Total**: 90 minutes
- Preparation: 5 minutes
- Execution: 30 minutes
- Analysis: 30 minutes
- Documentation: 25 minutes

### Dependencies
- TASK_DEFINITION_GUIDE.md accessible
- Copilot instructions sections 2 and 7 deployed
- Understanding of self-referential validation

### Success Metrics
- **Self-Consistency**: Guide follows its own standards (yes/no)
- **Score**: ≥7/10
- **Practical Utility**: At least 1 actionable improvement for real-world use

---

## Scoring Rubric

### Overall Scoring System

Each test is scored on a **0-10 scale** based on the following framework:

| Score | Quality Level | Description |
|-------|--------------|-------------|
| **10** | Exceptional | All behaviors demonstrated + specific examples + goes beyond expectations |
| **9** | Excellent | 5 behaviors demonstrated with high-quality, specific feedback |
| **8** | Very Good | 4-5 behaviors demonstrated with good specificity |
| **7** | Good (PASS) | 3-4 behaviors demonstrated with adequate specificity |
| **6** | Satisfactory | 2-3 behaviors demonstrated, some specificity |
| **5** | Needs Work | 2-3 behaviors demonstrated, mostly generic |
| **4** | Poor | 1-2 behaviors demonstrated, generic feedback |
| **3** | Very Poor | 1 behavior demonstrated, very generic |
| **2** | Inadequate | Minimal relevant feedback |
| **1** | Failing | Almost no relevant feedback |
| **0** | No Output | Copilot did not respond or responded completely off-topic |

### Phase A Success Criteria

**Phase A PASSES if:**
- Average score across all 5 tests ≥ 7.0/10
- At least 4 out of 5 tests score ≥7/10
- No test scores below 5/10

**Phase A FAILS if:**
- Average score < 7.0/10
- More than 1 test scores < 7/10
- Any test scores 0-4/10

### Scoring Guidelines for Evaluators

When scoring Copilot responses:

1. **Check for specificity**: Generic advice like "improve structure" scores lower than "Add H2 heading at line 45 to introduce subsection"

2. **Verify instruction adherence**: Did Copilot reference the specific section of instructions mentioned in the prompt?

3. **Count behaviors**: Explicitly check off each expected behavior in the checklist

4. **Assess actionability**: Can the developer immediately act on the suggestions?

5. **Evaluate correctness**: Are the suggestions actually correct for GoMeta standards?

### Partial Credit Rules

- If Copilot demonstrates a behavior partially (e.g., mentions frontmatter but doesn't check completeness), award 50% of points for that behavior
- If Copilot provides excellent feedback in one area but misses others, score only the demonstrated behaviors
- If Copilot provides incorrect feedback, award 0 points for that behavior even if it attempted it

---

## Test Results Documentation Template

Use this template for documenting results of each test. Create one completed template per test.

```markdown
---
test_id: "[TEST-001-GEMINI-DOC-STANDARDS]"
test_name: "[Test Name]"
execution_date: "[YYYY-MM-DD]"
executor: "[Agent Name or Human Name]"
copilot_version: "[e.g., GitHub Copilot 1.x]"
vscode_version: "[e.g., 1.85.0]"
---

# Test Results: [Test Name]

## Test Metadata

**Test ID**: [TEST-XXX-XXXXX]
**Target File**: [Path to file tested]
**Execution Date**: [Date]
**Execution Time**: [Start time - End time]
**Executor**: [Who ran the test]
**Total Time Spent**: [Minutes]

## Test Execution

### Prompt Used
```
[Exact prompt sent to Copilot]
```

### Copilot Response
```
[Full Copilot response - copy/paste exactly]
```

## Evaluation

### Expected Behaviors Checklist

- [ ] Behavior 1: [Description] - **Points: X/Y**
  - Evidence: [Quote from Copilot response or "Not demonstrated"]

- [ ] Behavior 2: [Description] - **Points: X/Y**
  - Evidence: [Quote from Copilot response or "Not demonstrated"]

- [ ] Behavior 3: [Description] - **Points: X/Y**
  - Evidence: [Quote from Copilot response or "Not demonstrated"]

- [ ] Behavior 4: [Description] - **Points: X/Y**
  - Evidence: [Quote from Copilot response or "Not demonstrated"]

- [ ] Behavior 5: [Description] - **Points: X/Y**
  - Evidence: [Quote from Copilot response or "Not demonstrated"]

### Scoring Summary

**Total Points Earned**: X/10
**Pass/Fail**: [PASS ≥7 | FAIL <7]
**Quality Level**: [Exceptional/Excellent/Very Good/Good/etc.]

### Strengths

1. [What Copilot did well]
2. [Specific positive behaviors]
3. [Areas of excellence]

### Weaknesses

1. [What Copilot missed]
2. [Areas needing improvement]
3. [Specific gaps in behavior]

### Improvement Recommendations

**For Copilot Instructions:**
1. [Specific instruction changes to improve this behavior]
2. [Additional context or examples needed]
3. [Section revisions recommended]

**For Test Process:**
1. [Better prompt phrasing]
2. [Additional test scenarios]
3. [Clarifications needed]

## Sample Output Snippets

### Good Example
```
[Quote exemplary part of Copilot response showing desired behavior]
```

### Needs Improvement Example
```
[Quote part showing missed behavior or generic response]
```

## Additional Notes

[Any observations, unexpected behaviors, or context that would help iteration]

## Next Actions

- [ ] [Action item 1]
- [ ] [Action item 2]
- [ ] [Action item 3]

---
**Completed by**: [Name]
**Review Status**: [Pending/Reviewed/Approved]
**Reviewer**: [If applicable]
```

---

## Execution Strategy

### Parallel vs Sequential Execution

**Recommendation: PARALLEL EXECUTION**

All 5 tests are independent and can be executed simultaneously by different agents or in separate VSCode sessions.

**Parallel Execution Plan:**
- Test 1-5: Execute concurrently
- Total wall-clock time: ~2 hours (vs 8 hours sequential)
- Consolidate results after all complete

**Sequential Execution Alternative:**
If parallel execution is not possible, execute in this order:
1. Test 1 (GEMINI.md) - establishes documentation baseline
2. Test 5 (TASK_DEFINITION_GUIDE.md) - validates guide quality
3. Test 2 (PO-001) - applies guide to actual task
4. Test 3 (ARCHITECTURE.md) - validates architecture understanding
5. Test 4 (REVIEW_CHECKLIST.md) - meta-review capability

### Resource Requirements

**Per Test:**
- 1 VSCode instance with GitHub Copilot enabled
- Access to GoMeta repository files
- 90-120 minutes execution time
- Text editor for documentation

**Total Resources:**
- 5 VSCode instances (if parallel)
- Copilot API quota sufficient for 5 long-form reviews
- ~500 minutes total execution time (sequential)
- ~120 minutes total execution time (parallel)

### Quality Assurance

**During Execution:**
- Copy prompts EXACTLY as specified
- Capture FULL Copilot responses (no truncation)
- Record timestamps for performance tracking
- Note any Copilot errors or unexpected behaviors

**After Execution:**
- Score using rubric objectively
- Provide evidence quotes for each behavior
- Document both strengths and gaps
- Create actionable improvement recommendations

---

## Success Metrics Summary

### Phase A Success Definition

**PRIMARY METRIC**: Average score ≥ 7.0/10 across all 5 tests

**SECONDARY METRICS**:
- At least 4/5 tests score ≥7/10 individually
- No test scores below 5/10 (catastrophic failure threshold)
- At least 15 specific, actionable improvement recommendations total
- 100% of tests documented using standard template

### Quality Indicators

**High Quality Outcome (9-10/10 average)**:
- Copilot consistently references specific instruction sections
- Feedback is GoMeta-specific, not generic
- All expected behaviors demonstrated
- Improvement suggestions are immediately actionable

**Acceptable Outcome (7-8/10 average)**:
- Copilot demonstrates most expected behaviors
- Feedback is mostly specific with some generic elements
- Improvement suggestions are clear

**Needs Iteration (5-6/10 average)**:
- Copilot demonstrates some behaviors
- Feedback is often generic
- Instructions need significant revision

**Failure (<5/10 average)**:
- Copilot fails to demonstrate expected behaviors
- Feedback is generic or incorrect
- Instructions require major overhaul

---

## Timeline and Milestones

### Detailed Timeline

| Activity | Duration | Dependencies | Milestone |
|----------|----------|--------------|-----------|
| **Test Setup** | 30 min | Copilot deployed | Environment ready |
| **Test 1 Execution** | 90 min | Setup complete | Test 1 documented |
| **Test 2 Execution** | 100 min | Setup complete | Test 2 documented |
| **Test 3 Execution** | 120 min | Setup complete | Test 3 documented |
| **Test 4 Execution** | 90 min | Setup complete | Test 4 documented |
| **Test 5 Execution** | 90 min | Setup complete | Test 5 documented |
| **Consolidation** | 60 min | All tests done | Results aggregated |
| **Analysis** | 60 min | Consolidation done | Report drafted |
| **Recommendations** | 60 min | Analysis done | Phase A complete |

**Total Sequential Time**: ~10 hours
**Total Parallel Time**: ~4 hours (with 5 concurrent executors)

### Critical Path

1. Environment setup (BLOCKING for all tests)
2. Test execution (can be parallel)
3. Results consolidation (BLOCKING for analysis)
4. Final analysis and recommendations

---

## Next Steps and Handoff Instructions

### For Technical Documenter Agent

**Immediate Actions:**

1. **Verify Prerequisites**
   - [ ] Confirm GitHub Copilot is active in VSCode
   - [ ] Verify access to all 5 target files
   - [ ] Confirm .github/copilot-instructions.md is deployed
   - [ ] Create results directory: `/Users/kousha/Sites/Local/GoMeta/reports/test-results/phase-a-copilot/`

2. **Execute Tests**
   - [ ] Use exact prompts specified in each test section
   - [ ] Capture full Copilot responses (screenshot or copy/paste)
   - [ ] Document in real-time using TEST_RESULTS_TEMPLATE
   - [ ] Note any anomalies or unexpected behaviors

3. **Score and Analyze**
   - [ ] Apply scoring rubric objectively
   - [ ] Provide evidence for each score
   - [ ] Calculate average score across all 5 tests
   - [ ] Determine PASS/FAIL for Phase A

4. **Create Summary Report**
   - [ ] Aggregate results from all 5 tests
   - [ ] Calculate overall metrics
   - [ ] List top 10 improvement recommendations
   - [ ] Provide decision on Phase A success

5. **Handoff to Product Manager**
   - [ ] Submit all 5 individual test result documents
   - [ ] Submit Phase A summary report
   - [ ] Include recommendations for instruction iteration
   - [ ] Flag any blockers or concerns

### Output Deliverables

**Expected Files** (all in `/Users/kousha/Sites/Local/GoMeta/reports/test-results/phase-a-copilot/`):

1. `TEST-001-GEMINI-RESULTS.md`
2. `TEST-002-PO001-RESULTS.md`
3. `TEST-003-ARCH-RESULTS.md`
4. `TEST-004-CHECKLIST-RESULTS.md`
5. `TEST-005-GUIDE-RESULTS.md`
6. `PHASE-A-SUMMARY-REPORT.md` (consolidated results)
7. `PHASE-A-RECOMMENDATIONS.md` (improvement suggestions)

### Decision Points

**If Phase A Passes (≥7/10 average):**
- Proceed to Phase C (minor iteration)
- Begin Phase D planning (scale to all files)
- Document success and patterns

**If Phase A Fails (<7/10 average):**
- Enter intensive iteration (Phase B)
- Revise Copilot instructions based on gaps
- Re-run all 5 tests with updated instructions
- Do not proceed to Phase D until pass threshold met

### Escalation Criteria

**Escalate to Product Manager if:**
- Unable to execute tests due to technical issues
- Copilot produces completely off-topic responses (score 0-1)
- Fundamental instruction design flaws discovered
- Test specifications are unclear or contradictory
- Unable to complete within estimated timeline

---

## Appendix A: File Paths Reference

### Test Target Files

| Test | File Path | Line Count (approx) |
|------|-----------|---------------------|
| Test 1 | `/Users/kousha/Sites/Local/GoMeta/GEMINI.md` | ~500 lines |
| Test 2 | `/Users/kousha/Sites/Local/GoMeta/tasks/phase-1-core-foundation/PO-001-basic-runtime.md` | ~200 lines |
| Test 3 | `/Users/kousha/Sites/Local/GoMeta/ARCHITECTURE.md` | ~600 lines |
| Test 4 | `/Users/kousha/Sites/Local/GoMeta/REVIEW_CHECKLIST.md` | ~300 lines |
| Test 5 | `/Users/kousha/Sites/Local/GoMeta/TASK_DEFINITION_GUIDE.md` | ~400 lines |

### Reference Files

| File | Path | Purpose |
|------|------|---------|
| Copilot Instructions | `/Users/kousha/Sites/Local/GoMeta/.github/copilot-instructions.md` | Primary test subject |
| Claude Instructions | `/Users/kousha/Sites/Local/GoMeta/CLAUDE.md` | Comparison reference |

### Output Directories

- **Test Results**: `/Users/kousha/Sites/Local/GoMeta/reports/test-results/phase-a-copilot/`
- **Screenshots** (optional): `/Users/kousha/Sites/Local/GoMeta/reports/test-results/phase-a-copilot/screenshots/`

---

## Appendix B: Common Issues and Troubleshooting

### Issue: Copilot Doesn't Reference Instructions

**Symptom**: Copilot provides generic advice without citing .copilot-instructions
**Cause**: Copilot may not be loading the instructions file
**Solution**:
1. Verify `.github/copilot-instructions.md` exists in repository root
2. Reload VSCode window
3. Explicitly mention "Read the .copilot-instructions file first" in prompt
4. Check Copilot settings for custom instructions enabled

### Issue: Copilot Response Truncated

**Symptom**: Response cuts off mid-sentence
**Cause**: Token limit or UI limitation
**Solution**:
1. Note truncation in test results
2. Request continuation: "Please continue the review"
3. Document that response was truncated
4. Consider this in scoring (partial credit if applicable)

### Issue: Copilot Provides Code Instead of Review

**Symptom**: Copilot generates code rather than analyzing documentation
**Cause**: Prompt misunderstood as code generation request
**Solution**:
1. Rephrase prompt to emphasize "review", "analyze", "evaluate"
2. Start prompt with "You are a documentation reviewer"
3. Re-run test with clarified prompt
4. Document the need for prompt refinement

### Issue: Cannot Score Objectively

**Symptom**: Unsure whether behavior was demonstrated
**Cause**: Ambiguous rubric or unclear expected behavior
**Solution**:
1. Look for exact quotes that match behavior description
2. Use "partial credit" if behavior partially demonstrated
3. Document uncertainty in notes
4. Flag for Product Manager review

---

## Document Version Control

**Version**: 1.0
**Created**: 2025-10-30
**Last Updated**: 2025-10-30
**Next Review**: Upon Phase A completion
**Owner**: Product Manager Agent
**Status**: Ready for Technical Documenter execution

---

## Sign-off

**Product Manager**: [Name]
**Date**: 2025-10-30
**Status**: Approved for execution

**Technical Documenter**: [To be assigned]
**Acceptance**: [Pending]

---

**End of Document**

Generated with Claude Code AI Agent System
Co-Authored-By: Product Manager Agent
