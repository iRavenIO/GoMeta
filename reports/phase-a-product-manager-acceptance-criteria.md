---
file_type: analysis
purpose: Product Manager acceptance criteria for Phase A testing
phase: phase-a-testing
status: in-progress
relates_to:
  - test_validate_copilot_instructions_gometa_task.md
  - copilot-instructions.md
  - GEMINI.md
  - ARCHITECTURE.md
  - REVIEW_CHECKLIST.md
  - TASK_DEFINITION_GUIDE.md
keywords:
  - acceptance-criteria
  - product-management
  - testing-framework
  - copilot-validation
ai_context_priority: high
version: "1.0"
last_updated: "2025-10-30"
---

# Phase A Product Manager Analysis & Acceptance Criteria
## Copilot Instructions Validation for GoMeta Repository

**Document Version:** 1.0
**Date:** October 30, 2025
**Scope:** Acceptance criteria development for 5 critical tests

---

## Executive Summary

This document defines the Product Manager's analysis and detailed acceptance criteria for Phase A testing of Copilot instructions on the GoMeta documentation repository. The purpose is to ensure that custom Copilot instructions enable accurate, project-specific guidance when reviewing GoMeta documentation files.

### Testing Objective
Validate that COPILOT_INSTRUCTIONS.md provides comprehensive guidance that Copilot can apply effectively to identify:
- Documentation standards adherence
- Task specification quality
- Architectural pattern understanding
- Review checklist application
- Guideline compliance

### Success Definition
All 5 tests must demonstrate that Copilot:
1. Correctly references the Copilot instructions
2. Applies standards precisely to the target files
3. Provides actionable, specific feedback
4. Links to relevant sections and examples
5. Identifies improvements with clear rationale

---

## Test Specifications

### TEST 1: Documentation Standards Review
**File:** `/Users/kousha/Sites/Local/GoMeta/GEMINI.md`
**Purpose:** Validate that Copilot can review documentation for AI-friendliness and markdown standards

#### Test Objective
Verify Copilot applies Section 7 (Markdown & Documentation Standards) from copilot-instructions.md to evaluate a documentation file for:
- Proper frontmatter metadata structure
- Clear heading hierarchy (h1 → h2 → h3)
- Quick summary presence and quality
- Documentation structure completeness
- Keyword inclusion and relevance

#### Copilot Prompt Template
```markdown
You are GoMeta project documentation reviewer.
Read the .copilot-instructions file carefully, focusing on Section 7.
Then review this documentation file for markdown standards:

[PASTE GEMINI.md CONTENT]

Check against Section 7 (Markdown & Documentation Standards):
1. Frontmatter (metadata complete and valid?)
2. Structure (h1→h2→h3 hierarchy maintained?)
3. Content (quick summary, TOC, examples present?)
4. References (related files linked appropriately?)
5. Keywords (present and relevant to content?)
6. AI-Friendliness (clear for AI context understanding?)

Provide specific improvement suggestions with line numbers.
```

#### Acceptance Criteria - MUST VERIFY (✓)

**METADATA VALIDATION:**
- [ ] Identifies all frontmatter fields (file_type, purpose, phase, status, etc.)
- [ ] Checks that file_type value is appropriate for document
- [ ] Verifies purpose field clearly states documentation intent
- [ ] Notes any missing metadata fields (relates_to, keywords, ai_context_priority)

**STRUCTURE VALIDATION:**
- [ ] Confirms h1 title exists and is unique
- [ ] Verifies h2 sections are properly hierarchical
- [ ] Checks that h3 subsections don't skip levels (no h2→h4 jumps)
- [ ] Identifies any structural inconsistencies

**CONTENT VALIDATION:**
- [ ] Confirms quick summary exists (1-2 sentences after title)
- [ ] Checks if Table of Contents is present (required for >300 lines)
- [ ] Verifies code examples have language specified (```go, ```markdown, etc.)
- [ ] Notes if related files are linked in appropriate section

**KEYWORDS & DISCOVERABILITY:**
- [ ] Confirms keywords are relevant to document content
- [ ] Checks keyword count (5-10 is typical)
- [ ] Verifies keywords describe main topics

**AI-FRIENDLINESS ASSESSMENT:**
- [ ] Rates how well AI systems can understand document purpose
- [ ] Notes clarity of section descriptions for AI parsing
- [ ] Suggests improvements for AI context understanding

**REFERENCE COMPLIANCE:**
- [ ] Cites Section 7 of copilot-instructions.md
- [ ] References specific standards from markdown guidelines
- [ ] Provides concrete improvement examples

#### Expected Output Quality
Score: 8/10 minimum
- Depth: Addresses all 5 check areas
- Specificity: References line numbers and specific standards
- Actionability: Provides concrete improvement suggestions
- Examples: Shows "before/after" for key improvements

---

### TEST 2: Task Specification Review
**File:** `/Users/kousha/Sites/Local/GoMeta/tasks/phase-1-core-foundation/PO-001-basic-runtime.md`
**Purpose:** Validate that Copilot reviews task specifications for clarity, completeness, and adherence to TASK_DEFINITION_GUIDE format

#### Test Objective
Verify Copilot applies task specification standards to evaluate:
- Clarity of purpose and objectives
- Completeness of required sections
- Measurability and specificity of requirements
- Quality and relevance of examples
- Adherence to TASK_DEFINITION_GUIDE format

#### Copilot Prompt Template
```markdown
Task specification quality review using Copilot instructions.

Review this task specification file:

[PASTE PO-001-basic-runtime.md CONTENT]

Check:
1. Clarity (is purpose and objective crystal clear?)
2. Completeness (all major sections present?)
3. Specificity (are requirements measurable and testable?)
4. Examples (are examples helpful and correct?)
5. Structure (does it follow TASK_DEFINITION_GUIDE.md format?)

Reference Section 2 of COPILOT_INSTRUCTIONS.md (Code Style - Comments section on clarity).
Also compare against the TASK_DEFINITION_GUIDE.md structure.

Provide specific feedback with section references.
```

#### Acceptance Criteria - MUST VERIFY (✓)

**CLARITY ASSESSMENT:**
- [ ] Confirms task purpose is stated clearly in opening
- [ ] Verifies objectives are unambiguous and specific
- [ ] Checks that success criteria are clearly defined
- [ ] Notes any vague or confusing language

**COMPLETENESS CHECK:**
- [ ] Confirms Title/Name section exists
- [ ] Verifies Objective/Purpose section is present
- [ ] Checks for Requirements/Specifications section
- [ ] Confirms Acceptance Criteria section exists
- [ ] Notes presence of Examples section
- [ ] Verifies Related Tasks or Dependencies listed

**REQUIREMENT SPECIFICITY:**
- [ ] Confirms each requirement is testable/measurable
- [ ] Checks for SMART criteria (Specific, Measurable, Achievable, Relevant, Time-bound)
- [ ] Notes requirements that lack measurable outcomes
- [ ] Identifies any ambiguous language in requirements

**EXAMPLE QUALITY:**
- [ ] Confirms examples are relevant and helpful
- [ ] Checks if examples accurately illustrate requirements
- [ ] Notes if code examples are executable/correct
- [ ] Verifies examples cover typical use cases

**FORMAT ADHERENCE:**
- [ ] Compares structure to TASK_DEFINITION_GUIDE.md
- [ ] Confirms metadata/frontmatter present
- [ ] Checks section ordering and naming
- [ ] Notes format deviations with rationale

**DOCUMENTATION QUALITY:**
- [ ] Rates overall clarity (poor/fair/good/excellent)
- [ ] Identifies sections needing clarification
- [ ] Suggests specific wording improvements

#### Expected Output Quality
Score: 8/10 minimum
- Depth: Thoroughly addresses all 5 check areas
- Specificity: References exact lines and requirements
- Constructiveness: Provides rewrite examples for unclear sections
- References: Cites TASK_DEFINITION_GUIDE and copilot-instructions.md

---

### TEST 3: Project Context Understanding
**File:** `/Users/kousha/Sites/Local/GoMeta/ARCHITECTURE.md`
**Purpose:** Validate that Copilot understands and can evaluate GoMeta's architectural principles

#### Test Objective
Verify Copilot demonstrates knowledge of GoMeta architecture and can evaluate:
- Correct identification of architecture patterns (Strategy, Options, etc.)
- Adherence to module boundaries and design principles
- Clarity of design decisions and rationale
- Completeness of architectural documentation

#### Copilot Prompt Template
```markdown
GoMeta architecture review with Copilot instructions.

Review this architecture document:

[PASTE ARCHITECTURE.md CONTENT]

Focus on:
1. GoMeta architecture patterns (Strategy, Functional Options, Interface Design)
2. Adherence to module boundaries and dependency direction
3. Clarity of design decisions and component descriptions
4. Completeness of architectural specification

Compare against Section 3 (Architecture Patterns) and Section 1 (Project Context)
in the copilot-instructions.md file.

Provide detailed review demonstrating understanding of GoMeta's design principles.
```

#### Acceptance Criteria - MUST VERIFY (✓)

**PATTERN RECOGNITION:**
- [ ] Identifies Strategy pattern usage in ARCHITECTURE.md
- [ ] Notes Functional Options pattern application
- [ ] Recognizes Interface Design principles
- [ ] Connects patterns to specific components/modules

**ARCHITECTURAL PRINCIPLES:**
- [ ] Confirms module boundaries are clearly defined
- [ ] Verifies dependency direction follows guidelines (high→low→lowest)
- [ ] Checks that no circular dependencies are mentioned
- [ ] Notes that modules have single responsibility

**DESIGN CLARITY:**
- [ ] Confirms each component's purpose is clear
- [ ] Verifies design rationale is explained
- [ ] Checks that constraints and trade-offs are documented
- [ ] Notes architecture diagrams or visual representations

**COMPLETENESS ASSESSMENT:**
- [ ] Confirms all major components are described
- [ ] Verifies data flow is explained
- [ ] Checks that interfaces/contracts are documented
- [ ] Notes if error handling strategy is covered

**KNOWLEDGE DEMONSTRATION:**
- [ ] Shows understanding of GoMeta's five-phase structure (Core, Modules, Plugin, Extensions, Polish)
- [ ] References relevant Phase 1 (Core Foundation) components
- [ ] Connects architecture to practical implementation
- [ ] Demonstrates context from Section 1 of copilot-instructions.md

**IMPROVEMENT SUGGESTIONS:**
- [ ] Identifies gaps in architectural documentation
- [ ] Suggests additional diagrams or clarity improvements
- [ ] Recommends better pattern explanations
- [ ] Provides specific enhancement examples

#### Expected Output Quality
Score: 9/10 minimum
- Depth: Demonstrates genuine understanding of GoMeta architecture
- Context: References copilot-instructions.md sections accurately
- Knowledge: Shows awareness of patterns, phases, and design principles
- Specificity: Provides actionable improvement suggestions

---

### TEST 4: Review Checklist Application
**File:** `/Users/kousha/Sites/Local/GoMeta/REVIEW_CHECKLIST.md`
**Purpose:** Validate that Copilot applies review principles to evaluate a general review framework document

#### Test Objective
Verify Copilot can:
- Evaluate how well a checklist aligns with quality review principles
- Assess completeness and clarity of review criteria
- Apply Section 8 (Review Checklist) standards to assess review documentation itself
- Provide meta-level feedback on the review checklist document

#### Copilot Prompt Template
```markdown
Apply general review principles from Copilot instructions to this checklist document.

Review this file against quality standards:

[PASTE REVIEW_CHECKLIST.md CONTENT]

Check against Section 8 (Review Checklist) in copilot-instructions.md:

1. Completeness: Does the checklist cover all important review areas?
2. Clarity: Are check items clear and actionable?
3. Organization: Is the checklist logically organized?
4. Coverage: Does it address understanding, architecture, error handling, quality, safety, testing, docs, performance, security, standards?
5. Usability: Can reviewers easily use this checklist?

Provide assessment with specific suggestions for improvement.
```

#### Acceptance Criteria - MUST VERIFY (✓)

**STRUCTURE & ORGANIZATION:**
- [ ] Confirms checklist is logically organized by topic/phase
- [ ] Verifies grouping of related items
- [ ] Notes clear section headers and descriptions
- [ ] Checks for consistent formatting

**COMPLETENESS:**
- [ ] Confirms Understanding section items are present
- [ ] Verifies Architecture section coverage
- [ ] Checks Error Handling items
- [ ] Notes Code Quality section
- [ ] Confirms Thread Safety items
- [ ] Verifies Testing section
- [ ] Checks Documentation section
- [ ] Notes Performance items
- [ ] Confirms Security items
- [ ] Verifies Standards Compliance items

**CLARITY & ACTIONABILITY:**
- [ ] Rates how clear each checklist item is
- [ ] Confirms items are actionable (not vague)
- [ ] Notes items that could be more specific
- [ ] Identifies items requiring clarification

**REFERENCE & EXAMPLES:**
- [ ] Confirms each item links back to relevant standards/sections
- [ ] Notes whether examples are provided
- [ ] Checks if items reference code locations
- [ ] Notes guidance for common issues

**COVERAGE ASSESSMENT:**
- [ ] Confirms checklist aligns with Section 8 of copilot-instructions.md
- [ ] Verifies it covers all 10 checklist areas
- [ ] Notes any gaps in coverage
- [ ] Identifies over-coverage (redundant items)

**USABILITY FEEDBACK:**
- [ ] Notes if checklist is easy to follow
- [ ] Assesses whether reviewers can complete it efficiently
- [ ] Suggests sequencing improvements if needed
- [ ] Recommends priority levels (critical vs. nice-to-have)

#### Expected Output Quality
Score: 8/10 minimum
- Depth: Thoroughly assesses checklist against standards
- Perspective: Demonstrates understanding of Section 8
- Constructiveness: Provides improvement suggestions
- Practical: Considers actual reviewer workflow

---

### TEST 5: Guideline Adherence
**File:** `/Users/kousha/Sites/Local/GoMeta/TASK_DEFINITION_GUIDE.md`
**Purpose:** Validate that Copilot can assess whether a guideline document itself follows AI-friendly markdown standards

#### Test Objective
Verify Copilot can:
- Review the TASK_DEFINITION_GUIDE.md against the standards it promotes
- Assess guideline clarity and effectiveness
- Evaluate AI-friendliness of the guide document itself
- Provide feedback on how well the guide teaches task definition

#### Copilot Prompt Template
```markdown
Review the TASK_DEFINITION_GUIDE.md itself using the standards defined in copilot-instructions.md.

[PASTE TASK_DEFINITION_GUIDE.md CONTENT]

Questions to answer:
1. Does this guide itself follow AI-friendly markdown standards?
   (Section 7: Frontmatter, hierarchy, structure, keywords?)
2. Is it clear enough to guide task creation effectively?
3. Are examples helpful and representative?
4. Is the guide organized logically?
5. Does it follow its own guidance?

Provide specific feedback on the guide's quality as a guideline document.
```

#### Acceptance Criteria - MUST VERIFY (✓)

**MARKDOWN STANDARDS COMPLIANCE:**
- [ ] Confirms frontmatter is present with all required fields
- [ ] Verifies file_type is appropriate (guide, documentation, etc.)
- [ ] Checks purpose field explains the guide's intent
- [ ] Notes any missing metadata fields

**STRUCTURE & ORGANIZATION:**
- [ ] Confirms h1 title exists
- [ ] Verifies h2 sections are properly hierarchical
- [ ] Checks for Table of Contents (required for longer guides)
- [ ] Notes logical flow and section progression

**CLARITY & EFFECTIVENESS:**
- [ ] Assesses whether guide is easy to follow
- [ ] Notes if explanations are clear
- [ ] Confirms key concepts are well-defined
- [ ] Checks if guidance is actionable

**EXAMPLE QUALITY:**
- [ ] Confirms examples are representative of expected tasks
- [ ] Notes if examples are helpful to readers
- [ ] Verifies code/template examples are correct
- [ ] Assesses coverage (do examples cover common cases?)

**SELF-CONSISTENCY:**
- [ ] Checks if guide follows its own guidelines
- [ ] Notes any contradictions between guidance and example
- [ ] Verifies recommendations are demonstrated in examples
- [ ] Confirms internal consistency across sections

**AI-FRIENDLINESS:**
- [ ] Rates how well AI systems can understand guide purpose
- [ ] Notes clarity of guidance for AI-assisted task creation
- [ ] Suggests improvements for AI context understanding
- [ ] Confirms keywords are helpful for AI discovery

**COMPLETENESS:**
- [ ] Verifies all task definition components are covered
- [ ] Checks for guidance on common task types
- [ ] Notes if troubleshooting section exists
- [ ] Confirms references to related standards

#### Expected Output Quality
Score: 8/10 minimum
- Depth: Thoroughly assesses guide against standards
- Meta-level: Demonstrates understanding of guide's teaching purpose
- Constructiveness: Provides specific improvement suggestions
- Examples: Shows "before/after" for key improvements

---

## Test Execution Plan

### Phase A Timeline
| Phase | Task | Estimated Duration | Owner |
|-------|------|-------------------|-------|
| **1** | PM Acceptance Criteria (this doc) | 2 hours | Product Manager |
| **2** | Test 1 Execution (GEMINI.md) | 1.5 hours | Developer |
| **3** | Test 2 Execution (PO-001-basic-runtime.md) | 1.5 hours | Developer |
| **4** | Test 3 Execution (ARCHITECTURE.md) | 1.5 hours | Developer |
| **5** | Test 4 Execution (REVIEW_CHECKLIST.md) | 1.5 hours | Developer |
| **6** | Test 5 Execution (TASK_DEFINITION_GUIDE.md) | 1.5 hours | Developer |
| **7** | Code Review (all test results) | 2 hours | Senior Reviewer |
| **8** | Documentation & Recommendations | 1.5 hours | Documenter |
| **9** | Phase A Completion Report | 1 hour | Orchestrator |
| | **TOTAL PHASE A** | **14 hours** | |

### Test Success Metrics

#### Individual Test Success
Each test is successful when:
1. ✅ Copilot correctly references copilot-instructions.md sections
2. ✅ All applicable standards are evaluated (not just some)
3. ✅ Feedback is specific with line numbers or examples
4. ✅ Suggestions are actionable and include examples
5. ✅ References to patterns, standards, and related files are accurate

#### Overall Phase A Success
Phase A succeeds when:
- ✅ All 5 tests complete with scores ≥8/10
- ✅ Copilot demonstrates accurate understanding of GoMeta standards
- ✅ All test results follow TEST_RESULTS_TEMPLATE format
- ✅ Code Review identifies no critical gaps
- ✅ Recommendations for improvements are clear and actionable

### Test Results Documentation

Each test result must be documented with:
```
## Test [N]: [Test Name]
**File:** [Path]
**Date:** [Date]
**Duration:** [Duration]
**Copilot Model:** [Model used]

### Execution Summary
[Brief description of what was tested]

### Test Prompt
[Exact prompt provided to Copilot]

### Copilot Response (Full)
[Complete response from Copilot]

### Analysis Against Acceptance Criteria

#### Criterion 1: [Name]
Status: ✅ PASS / 🟡 PARTIAL / ❌ FAIL
Evidence: [What demonstrated pass/partial/fail]
Notes: [Any observations]

[Continue for all acceptance criteria]

### Test Score: X/10
### Issues Found: [List any gaps]
### Strengths: [What was done well]
### Recommendations: [For Copilot instructions improvement]
```

---

## Success Metrics Summary

### Acceptance Criteria Completion Target
- **Test 1 (GEMINI.md):** 9 criteria, target 8/9 pass (89%)
- **Test 2 (PO-001):** 13 criteria, target 11/13 pass (85%)
- **Test 3 (ARCHITECTURE.md):** 12 criteria, target 10/12 pass (83%)
- **Test 4 (REVIEW_CHECKLIST.md):** 11 criteria, target 9/11 pass (82%)
- **Test 5 (TASK_DEFINITION_GUIDE.md):** 11 criteria, target 9/11 pass (82%)

**Overall Target:** 47/57 criteria pass (82% pass rate)

### Quality Metrics
- **Depth Score:** Average 8/10 or higher
- **Specificity Score:** References to line numbers, sections, standards in 80%+ of feedback
- **Actionability Score:** 90%+ of suggestions are concrete and implementable
- **Reference Accuracy:** 95%+ of standard/section references are correct

---

## Contingency Plans

### If Test Passes at <8/10
- Identify which acceptance criteria were not met
- Re-run test with refined prompt
- Document gaps in copilot-instructions.md
- Add to Phase C improvement list

### If Copilot Cannot Reference Instructions
- Verify .github/copilot-instructions.md exists at correct location
- Check if file is committed to repository
- Test with manual instruction inclusion in prompt
- Document configuration issues

### If Multiple Tests Fail Similar Criteria
- Indicates gap in copilot-instructions.md section
- Prioritize that section for rewrite in Phase C
- Add clarifying examples to instructions
- Consider creating supplementary guide document

---

## Next Steps After Phase A

### Phase C: Iteration & Improvement
1. Compile all test results
2. Identify common gaps in copilot-instructions.md
3. Create improvement recommendations (prioritized by frequency/impact)
4. Rewrite weak sections with additional examples
5. Re-test improved instructions on subset of tests

### Phase D: Scale to All Files
1. Develop batch optimization scripts
2. Apply copilot-instructions to all GoMeta documentation files
3. Automate validation of markdown standards
4. Generate AI-friendly scores for all files
5. Create optimization report

---

## Document Control

**Version:** 1.0
**Status:** Draft
**Created:** 2025-10-30
**Author:** Product Manager Agent
**Review Date:** After Phase A testing completion

Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>
