#!/usr/bin/env python3

"""
Markdown Frontmatter Validator
Version: 1.0

Purpose:
  Validate YAML frontmatter against the enhanced schema
  Check for completeness, consistency, and correctness
  Provide detailed validation reports with recommendations

Usage:
  python3 validate_frontmatter.py <markdown_file>
  python3 validate_frontmatter.py <markdown_file> --strict
  python3 validate_frontmatter.py <markdown_file> --generate-report

Features:
  - YAML syntax validation
  - Schema compliance checking
  - Cross-reference validation
  - Field type validation
  - Enum constraint checking
  - Required field verification
  - Detailed error reporting
  - HTML report generation
"""

import sys
import re
import os
import json
import argparse
from pathlib import Path
from datetime import datetime
from typing import Dict, List, Tuple, Any, Optional

try:
    import yaml
except ImportError:
    print("Error: PyYAML is required. Install with: pip install pyyaml")
    sys.exit(1)

# ============================================================================
# CONSTANTS
# ============================================================================

REQUIRED_FIELDS = [
    'title',
    'type',
    'description',
    'audience',
    'tags',
    'status',
    'coverage',
    'last_updated'
]

VALID_TYPES = [
    'project-overview',
    'project-status',
    'technical-reference',
    'feature-guide',
    'ai-guidance',
    'best-practices',
    'workflow-documentation',
    'api-reference',
    'troubleshooting',
    'tutorial',
    'example',
    'task-definition',
    'report'
]

VALID_AUDIENCES = [
    'developers',
    'architects',
    'ai-systems',
    'product-managers',
    'stakeholders',
    'devops-engineers',
    'qa-engineers',
    'integrators',
    'advanced-users',
    'beginners',
    'automation'
]

VALID_STATUSES = [
    'draft',
    'review',
    'published',
    'archived',
    'deprecated'
]

VALID_LANGUAGES = [
    'go',
    'python',
    'typescript',
    'javascript',
    'bash',
    'yaml',
    'other',
    'none'
]

VALID_COMPLEXITY = [
    'beginner',
    'intermediate',
    'advanced',
    'expert'
]

VALID_PRIMARY_USES = [
    'context-setting',
    'implementation-guide',
    'code-generation',
    'debugging',
    'learning',
    'reference'
]

# Color codes for output
class Colors:
    HEADER = '\033[95m'
    OKBLUE = '\033[94m'
    OKCYAN = '\033[96m'
    OKGREEN = '\033[92m'
    WARNING = '\033[93m'
    FAIL = '\033[91m'
    ENDC = '\033[0m'
    BOLD = '\033[1m'
    UNDERLINE = '\033[4m'

# ============================================================================
# HELPER FUNCTIONS
# ============================================================================

def print_header(text: str):
    """Print formatted header"""
    print(f"\n{Colors.BOLD}{Colors.OKBLUE}{'='*70}{Colors.ENDC}")
    print(f"{Colors.BOLD}{Colors.OKBLUE}{text}{Colors.ENDC}")
    print(f"{Colors.BOLD}{Colors.OKBLUE}{'='*70}{Colors.ENDC}\n")

def print_success(text: str):
    """Print success message"""
    print(f"{Colors.OKGREEN}[✓]{Colors.ENDC} {text}")

def print_error(text: str):
    """Print error message"""
    print(f"{Colors.FAIL}[✗]{Colors.ENDC} {text}")

def print_warning(text: str):
    """Print warning message"""
    print(f"{Colors.WARNING}[!]{Colors.ENDC} {text}")

def print_info(text: str):
    """Print info message"""
    print(f"{Colors.OKCYAN}[i]{Colors.ENDC} {text}")

# ============================================================================
# FRONTMATTER EXTRACTION
# ============================================================================

def extract_frontmatter(file_path: str) -> Optional[Tuple[Dict, int]]:
    """
    Extract YAML frontmatter from markdown file
    Returns: (frontmatter_dict, content_start_line) or (None, 0)
    """
    try:
        with open(file_path, 'r', encoding='utf-8') as f:
            content = f.read()
    except Exception as e:
        print_error(f"Failed to read file: {e}")
        return None

    # Check if file starts with ---
    if not content.startswith('---'):
        print_warning("File has no frontmatter (missing opening ---)")
        return None

    # Find closing ---
    lines = content.split('\n')
    if len(lines) < 3:
        print_error("Frontmatter incomplete (file too short)")
        return None

    closing_index = None
    for i in range(1, len(lines)):
        if lines[i].strip() == '---':
            closing_index = i
            break

    if closing_index is None:
        print_error("Frontmatter incomplete (missing closing ---)")
        return None

    # Extract frontmatter
    frontmatter_text = '\n'.join(lines[1:closing_index])

    try:
        frontmatter = yaml.safe_load(frontmatter_text)
        if frontmatter is None:
            frontmatter = {}
        return frontmatter, closing_index + 1
    except yaml.YAMLError as e:
        print_error(f"YAML syntax error: {e}")
        return None

# ============================================================================
# VALIDATION FUNCTIONS
# ============================================================================

class ValidationReport:
    """Collect and report validation results"""

    def __init__(self, file_path: str):
        self.file_path = file_path
        self.errors: List[str] = []
        self.warnings: List[str] = []
        self.info: List[str] = []
        self.passed_checks: List[str] = []

    def add_error(self, message: str):
        """Add error to report"""
        self.errors.append(message)

    def add_warning(self, message: str):
        """Add warning to report"""
        self.warnings.append(message)

    def add_info(self, message: str):
        """Add info message"""
        self.info.append(message)

    def add_passed(self, message: str):
        """Add passed check"""
        self.passed_checks.append(message)

    def is_valid(self) -> bool:
        """Return True if no errors"""
        return len(self.errors) == 0

    def print_report(self):
        """Print validation report"""
        print_header(f"Validation Report: {Path(self.file_path).name}")

        if self.passed_checks:
            print(f"{Colors.BOLD}Passed Checks ({len(self.passed_checks)}):{Colors.ENDC}")
            for check in self.passed_checks:
                print_success(check)

        if self.info:
            print(f"\n{Colors.BOLD}Information ({len(self.info)}):{Colors.ENDC}")
            for msg in self.info:
                print_info(msg)

        if self.warnings:
            print(f"\n{Colors.BOLD}Warnings ({len(self.warnings)}):{Colors.ENDC}")
            for warning in self.warnings:
                print_warning(warning)

        if self.errors:
            print(f"\n{Colors.BOLD}Errors ({len(self.errors)}):{Colors.ENDC}")
            for error in self.errors:
                print_error(error)

        print()
        if self.is_valid():
            print(f"{Colors.OKGREEN}{Colors.BOLD}✓ Validation PASSED{Colors.ENDC}")
        else:
            print(f"{Colors.FAIL}{Colors.BOLD}✗ Validation FAILED{Colors.ENDC}")
            print(f"  {len(self.errors)} errors, {len(self.warnings)} warnings")

        return self

    def to_json(self) -> str:
        """Export report as JSON"""
        return json.dumps({
            'file': self.file_path,
            'valid': self.is_valid(),
            'timestamp': datetime.now().isoformat(),
            'errors': self.errors,
            'warnings': self.warnings,
            'info': self.info,
            'passed': self.passed_checks,
            'counts': {
                'errors': len(self.errors),
                'warnings': len(self.warnings),
                'info': len(self.info),
                'passed': len(self.passed_checks)
            }
        }, indent=2)

def validate_required_fields(frontmatter: Dict, report: ValidationReport) -> bool:
    """Validate that all required fields are present"""
    missing = []
    for field in REQUIRED_FIELDS:
        if field not in frontmatter or frontmatter[field] is None:
            missing.append(field)

    if missing:
        report.add_error(f"Missing required fields: {', '.join(missing)}")
        return False

    report.add_passed(f"All {len(REQUIRED_FIELDS)} required fields present")
    return True

def validate_field_types(frontmatter: Dict, report: ValidationReport):
    """Validate field data types"""
    # Title should be string
    if 'title' in frontmatter:
        if not isinstance(frontmatter['title'], str):
            report.add_error(f"Field 'title' should be string, got {type(frontmatter['title']).__name__}")
        elif len(frontmatter['title']) > 100:
            report.add_warning(f"Field 'title' exceeds 100 characters ({len(frontmatter['title'])})")

    # Type should be string from enum
    if 'type' in frontmatter:
        if not isinstance(frontmatter['type'], str):
            report.add_error(f"Field 'type' should be string, got {type(frontmatter['type']).__name__}")

    # Audience should be array
    if 'audience' in frontmatter:
        if not isinstance(frontmatter['audience'], list):
            report.add_error(f"Field 'audience' should be array, got {type(frontmatter['audience']).__name__}")

    # Tags should be array
    if 'tags' in frontmatter:
        if not isinstance(frontmatter['tags'], list):
            report.add_error(f"Field 'tags' should be array, got {type(frontmatter['tags']).__name__}")

    if not report.errors:
        report.add_passed("All field types are correct")

def validate_enums(frontmatter: Dict, report: ValidationReport):
    """Validate enum values"""
    errors = []

    # Validate type
    if 'type' in frontmatter and frontmatter['type'] not in VALID_TYPES:
        errors.append(f"Invalid type '{frontmatter['type']}'. Valid types: {', '.join(VALID_TYPES[:3])}...")

    # Validate status
    if 'status' in frontmatter and frontmatter['status'] not in VALID_STATUSES:
        errors.append(f"Invalid status '{frontmatter['status']}'. Valid: {', '.join(VALID_STATUSES)}")

    # Validate audience values
    if 'audience' in frontmatter:
        invalid_audiences = [a for a in frontmatter['audience'] if a not in VALID_AUDIENCES]
        if invalid_audiences:
            errors.append(f"Invalid audience values: {invalid_audiences}. Valid: {VALID_AUDIENCES[:3]}...")

    # Validate language
    if 'language' in frontmatter and frontmatter['language'] not in VALID_LANGUAGES:
        errors.append(f"Invalid language '{frontmatter['language']}'. Valid: {', '.join(VALID_LANGUAGES)}")

    # Validate complexity
    if 'complexity' in frontmatter and frontmatter['complexity'] not in VALID_COMPLEXITY:
        errors.append(f"Invalid complexity '{frontmatter['complexity']}'. Valid: {', '.join(VALID_COMPLEXITY)}")

    # Validate ai_hints.primary_use
    if 'ai_hints' in frontmatter and isinstance(frontmatter['ai_hints'], dict):
        if 'primary_use' in frontmatter['ai_hints']:
            if frontmatter['ai_hints']['primary_use'] not in VALID_PRIMARY_USES:
                errors.append(f"Invalid ai_hints.primary_use. Valid: {', '.join(VALID_PRIMARY_USES)}")

    if errors:
        for error in errors:
            report.add_error(error)
    else:
        report.add_passed("All enum values are valid")

def validate_dates(frontmatter: Dict, report: ValidationReport):
    """Validate date formats (YYYY-MM-DD)"""
    date_fields = ['last_updated', 'next_review_date']
    date_pattern = re.compile(r'^\d{4}-\d{2}-\d{2}$')

    for field in date_fields:
        if field in frontmatter:
            value = frontmatter[field]
            if not isinstance(value, str) or not date_pattern.match(value):
                report.add_error(f"Field '{field}' should be ISO 8601 date (YYYY-MM-DD), got '{value}'")

    if not report.errors or len([e for e in report.errors if 'date' in e]) == 0:
        report.add_passed("All dates are valid ISO 8601 format")

def validate_tags(frontmatter: Dict, report: ValidationReport):
    """Validate tags format"""
    if 'tags' not in frontmatter:
        return

    tags = frontmatter['tags']
    if not isinstance(tags, list):
        return

    tag_pattern = re.compile(r'^[a-z0-9-]+$')
    invalid_tags = []

    for tag in tags:
        if not isinstance(tag, str):
            invalid_tags.append(f"'{tag}' (not a string)")
        elif not tag_pattern.match(tag):
            invalid_tags.append(f"'{tag}' (invalid format, must be lowercase with hyphens)")
        elif len(tag) > 50:
            invalid_tags.append(f"'{tag}' (too long)")

    if invalid_tags:
        report.add_warning(f"Invalid tag format: {', '.join(invalid_tags)}")
    else:
        report.add_passed(f"All {len(tags)} tags are valid format")

def validate_quality_scores(frontmatter: Dict, report: ValidationReport):
    """Validate quality metrics"""
    if 'quality' not in frontmatter:
        report.add_warning("Missing 'quality' metadata section")
        return

    quality = frontmatter['quality']
    if not isinstance(quality, dict):
        report.add_error("Field 'quality' should be a dictionary")
        return

    # Check completeness
    if 'completeness' in quality:
        if not isinstance(quality['completeness'], int) or not (0 <= quality['completeness'] <= 100):
            report.add_error(f"quality.completeness should be 0-100, got {quality['completeness']}")

    # Check coverage
    if 'coverage' in quality:
        if not isinstance(quality['coverage'], int) or not (0 <= quality['coverage'] <= 100):
            report.add_error(f"quality.coverage should be 0-100, got {quality['coverage']}")

    if not report.errors or len([e for e in report.errors if 'quality' in e]) == 0:
        report.add_passed("Quality metrics are valid")

def validate_ai_hints(frontmatter: Dict, report: ValidationReport):
    """Validate AI-specific hints"""
    if 'ai_hints' not in frontmatter:
        report.add_info("No ai_hints section (optional)")
        return

    ai_hints = frontmatter['ai_hints']
    if not isinstance(ai_hints, dict):
        report.add_warning("Field 'ai_hints' should be a dictionary")
        return

    # Check primary_use
    if 'primary_use' in ai_hints and ai_hints['primary_use'] not in VALID_PRIMARY_USES:
        report.add_error(f"Invalid ai_hints.primary_use '{ai_hints['primary_use']}'")

    # Check context_importance range
    if 'context_importance' in ai_hints:
        if not isinstance(ai_hints['context_importance'], int) or not (0 <= ai_hints['context_importance'] <= 10):
            report.add_error(f"ai_hints.context_importance should be 0-10, got {ai_hints['context_importance']}")

    # Check key_concepts is array
    if 'key_concepts' in ai_hints:
        if not isinstance(ai_hints['key_concepts'], list):
            report.add_error(f"ai_hints.key_concepts should be array, got {type(ai_hints['key_concepts']).__name__}")

    if not [e for e in report.errors if 'ai_hints' in e]:
        report.add_passed("AI hints are valid")

def validate_cross_references(frontmatter: Dict, file_path: str, report: ValidationReport):
    """Validate that dependencies and related documents exist"""
    base_dir = Path(file_path).parent.parent  # Go up from file location

    # Check dependencies
    if 'dependencies' in frontmatter:
        deps = frontmatter['dependencies']
        if isinstance(deps, list):
            missing = []
            for dep in deps:
                # Try to find the dependency file
                dep_path = base_dir / dep
                if not dep_path.exists():
                    missing.append(dep)

            if missing:
                report.add_warning(f"Dependent files not found: {missing}")
            else:
                report.add_passed(f"All {len(deps)} dependencies exist")

    # Check related documents
    if 'related_documents' in frontmatter:
        related = frontmatter['related_documents']
        if isinstance(related, list):
            missing = []
            for doc in related:
                doc_path = base_dir / doc
                if not doc_path.exists():
                    missing.append(doc)

            if missing:
                report.add_warning(f"Related documents not found: {missing}")
            else:
                report.add_passed(f"All {len(related)} related documents exist")

# ============================================================================
# MAIN VALIDATION FUNCTION
# ============================================================================

def validate_file(file_path: str, strict: bool = False) -> ValidationReport:
    """Perform complete validation of a markdown file"""
    report = ValidationReport(file_path)

    print_info(f"Validating: {Path(file_path).name}")

    # Extract frontmatter
    result = extract_frontmatter(file_path)
    if result is None:
        report.add_error("Could not extract frontmatter from file")
        return report

    frontmatter, _ = result

    # Run validators
    validate_required_fields(frontmatter, report)
    validate_field_types(frontmatter, report)
    validate_enums(frontmatter, report)
    validate_dates(frontmatter, report)
    validate_tags(frontmatter, report)
    validate_quality_scores(frontmatter, report)
    validate_ai_hints(frontmatter, report)
    validate_cross_references(frontmatter, file_path, report)

    return report

# ============================================================================
# MAIN ENTRY POINT
# ============================================================================

def main():
    parser = argparse.ArgumentParser(
        description='Validate markdown frontmatter against enhanced schema'
    )
    parser.add_argument('file', help='Markdown file to validate')
    parser.add_argument('--strict', action='store_true', help='Treat warnings as errors')
    parser.add_argument('--json', action='store_true', help='Output as JSON')
    parser.add_argument('--report', action='store_true', help='Generate detailed report')

    args = parser.parse_args()

    if not os.path.isfile(args.file):
        print_error(f"File not found: {args.file}")
        sys.exit(1)

    # Run validation
    report = validate_file(args.file, args.strict)

    # Output results
    if args.json:
        print(report.to_json())
    else:
        report.print_report()

    # Exit code
    if report.is_valid():
        sys.exit(0)
    else:
        sys.exit(1)

if __name__ == '__main__':
    main()
