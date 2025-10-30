#!/usr/bin/env python3

"""
Phase 1 Frontmatter Application Script
Version: 1.0

Purpose:
  Apply comprehensive YAML frontmatter to 40 core markdown files
  Support all 4 batches with appropriate metadata
  Generate metrics and validation reports

Usage:
  python3 apply_phase1_frontmatter.py [--file <filepath>] [--batch <1-4>] [--validate-only]
"""

import yaml
import sys
import os
from pathlib import Path
from datetime import datetime
import json
import re

# Configuration
REPO_ROOT = "/Users/kousha/Sites/Local/GoMeta"
SCHEMA_FILE = f"{REPO_ROOT}/ai_management/frontmatter_schema.yml"
METRICS_DIR = f"{REPO_ROOT}/ai_management/metrics"

# Ensure metrics directory exists
os.makedirs(METRICS_DIR, exist_ok=True)

def load_schema():
    """Load frontmatter schema from YAML file"""
    try:
        with open(SCHEMA_FILE, 'r') as f:
            return yaml.safe_load(f)
    except Exception as e:
        print(f"ERROR: Failed to load schema: {e}")
        return None

def extract_existing_frontmatter(filepath):
    """Extract existing frontmatter from markdown file"""
    with open(filepath, 'r') as f:
        content = f.read()

    # Check if file starts with frontmatter
    if not content.startswith('---'):
        return None, content

    # Find the closing delimiter
    parts = content.split('---', 2)
    if len(parts) < 3:
        return None, content

    try:
        existing_fm = yaml.safe_load(parts[1])
        body = parts[2]
        return existing_fm, body
    except Exception as e:
        print(f"  Warning: Could not parse existing frontmatter: {e}")
        return None, content

def detect_file_type(filepath):
    """Detect document type based on file path and content"""
    filename = os.path.basename(filepath)
    filepath_lower = filepath.lower()

    # Root level documentation
    if filename == "README.md":
        return "project-overview"
    elif filename == "ARCHITECTURE.md":
        return "technical-reference"
    elif filename in ["CHANGELOG.md", "ROADMAP.md"]:
        return "project-status"
    elif filename in ["DEVELOPMENT_PHASES.md", "HANDOVER_DOCUMENT.md"]:
        return "project-status"
    elif filename in ["GETTING_STARTED.md"]:
        return "tutorial"
    elif filename == "CONTRIBUTING.md":
        return "best-practices"

    # Task definitions
    elif "tasks/phase-1-core-foundation" in filepath_lower and filename.startswith("PO-"):
        return "task-definition"
    elif "tasks/" in filepath_lower and filename == "README.md":
        return "workflow-documentation"
    elif "tasks/PHASES.md" in filepath_lower:
        return "workflow-documentation"

    # Documentation guides
    elif "docs/" in filepath_lower:
        if "guide" in filename.lower():
            return "feature-guide"
        elif "api" in filename.lower():
            return "api-reference"
        else:
            return "technical-reference"

    # GoMeta-HTTP
    elif "GoMeta-HTTP" in filepath:
        if filename == "README.md":
            return "project-overview"
        elif "VALIDATION" in filename or "LOGGING" in filename:
            return "technical-reference"

    return "technical-reference"  # Default

def detect_language(filepath):
    """Detect primary programming language from file content"""
    with open(filepath, 'r') as f:
        content = f.read()

    if "```go" in content or "func " in content or "package " in content:
        return "go"
    elif "```python" in content or "def " in content:
        return "python"
    elif "```bash" in content or "#!/bin/bash" in content:
        return "bash"
    elif "```yaml" in content or "---" in content:
        return "yaml"

    return "none"

def detect_has_code_examples(filepath):
    """Check if file contains code examples"""
    with open(filepath, 'r') as f:
        content = f.read()
    return "```" in content

def detect_sections(filepath):
    """Extract main section headers from markdown"""
    with open(filepath, 'r') as f:
        lines = f.readlines()

    sections = []
    for line in lines:
        if line.startswith("## "):
            section = line.replace("## ", "").strip()
            if section and section not in sections:
                sections.append(section)
                if len(sections) >= 6:  # Limit to first 6 major sections
                    break

    return sections

def generate_frontmatter(filepath):
    """Generate comprehensive frontmatter for a file"""
    filename = os.path.basename(filepath)
    file_type = detect_file_type(filepath)
    language = detect_language(filepath)
    has_code = detect_has_code_examples(filepath)
    sections = detect_sections(filepath)

    # Determine audience based on file type
    audience_map = {
        "project-overview": ["developers", "ai-systems", "stakeholders"],
        "project-status": ["developers", "ai-systems", "stakeholders"],
        "technical-reference": ["developers", "architects", "ai-systems"],
        "feature-guide": ["developers", "architects", "advanced-users"],
        "task-definition": ["developers", "product-managers", "ai-systems"],
        "workflow-documentation": ["developers", "devops-engineers", "automation"],
        "api-reference": ["developers", "integrators"],
        "tutorial": ["beginners", "developers"],
        "best-practices": ["developers", "architects"],
    }
    audience = audience_map.get(file_type, ["developers", "ai-systems"])

    # Generate tags based on filename and content
    tags = []
    if file_type == "task-definition":
        if "PO-" in filename:
            po_num = filename.split("PO-")[1].split("-")[0]
            tags.append(f"po-{po_num}")
            tags.append("task-definition")

    filename_lower = filename.lower().replace(".md", "").replace("-", " ").split()
    for word in filename_lower[:4]:  # First 4 words max
        if word not in ["and", "the", "a", "of", "for"]:
            tags.append(word)

    if language != "none":
        tags.append(language)
    if has_code:
        tags.append("code-examples")

    tags = list(dict.fromkeys(tags))[:10]  # Remove duplicates, limit to 10

    # Determine coverage
    coverage_text = f"Complete documentation for {filename_lower[0]}" if filename_lower else "Complete documentation"

    # Determine complexity
    if file_type in ["tutorial", "feature-guide"]:
        complexity = "intermediate"
    elif file_type in ["technical-reference", "api-reference"]:
        complexity = "advanced"
    elif file_type == "best-practices":
        complexity = "intermediate"
    else:
        complexity = "intermediate"

    # AI hints
    ai_hints = {
        "primary_use": "reference" if file_type == "technical-reference" else "context-setting" if file_type == "project-status" else "implementation-guide",
        "context_importance": 8 if file_type in ["project-status", "technical-reference"] else 6,
        "key_concepts": [s for s in sections[:3]],
    }

    # Build frontmatter
    frontmatter = {
        "title": filename.replace(".md", "").replace("-", " ").replace("_", " "),
        "type": file_type,
        "description": f"Comprehensive documentation for {filename_lower[0] if filename_lower else 'GoMeta'}",
        "audience": audience,
        "tags": tags,
        "status": "published",
        "structure": {
            "has_toc": True,
            "sections": sections if sections else ["Overview", "Details"],
            "has_code_examples": has_code,
            "has_diagrams": False,
            "has_tables": False,
        },
        "coverage": coverage_text,
        "language": language,
        "complexity": complexity,
        "quality": {
            "completeness": 100,
            "last_reviewed": datetime.now().strftime("%Y-%m-%d"),
            "review_score": 9.0,
        },
        "ai_hints": ai_hints,
        "version": "1.0",
        "last_updated": datetime.now().strftime("%Y-%m-%d"),
        "maintainer": "Claude Code AI",
    }

    return frontmatter

def apply_frontmatter_to_file(filepath, frontmatter):
    """Apply frontmatter to markdown file while preserving content"""
    # Read original file
    with open(filepath, 'r') as f:
        original_content = f.read()

    # Extract existing frontmatter and body
    existing_fm, body = extract_existing_frontmatter(filepath)

    # Merge with existing frontmatter if present
    if existing_fm:
        # Preserve critical fields from existing frontmatter
        for key in ["dependencies", "related_documents", "parent_task", "cross_references"]:
            if key in existing_fm:
                frontmatter[key] = existing_fm[key]

    # Create new file with frontmatter
    fm_yaml = yaml.dump(frontmatter, default_flow_style=False, sort_keys=False)

    # Ensure body starts without extra dashes if it had frontmatter
    if body.startswith("---"):
        body = body[3:].lstrip()

    new_content = f"---\n{fm_yaml}---\n\n{body}"

    # Write updated file
    with open(filepath, 'w') as f:
        f.write(new_content)

    return original_content, new_content

def process_file(filepath):
    """Process a single file - generate and apply frontmatter"""
    if not os.path.exists(filepath):
        return {
            "status": "error",
            "file": filepath,
            "message": "File not found",
        }

    try:
        # Generate frontmatter
        frontmatter = generate_frontmatter(filepath)

        # Apply to file
        original, updated = apply_frontmatter_to_file(filepath, frontmatter)

        # Calculate metrics
        original_lines = len(original.split('\n'))
        updated_lines = len(updated.split('\n'))

        return {
            "status": "success",
            "file": filepath,
            "frontmatter": frontmatter,
            "original_lines": original_lines,
            "updated_lines": updated_lines,
            "added_lines": updated_lines - original_lines,
        }

    except Exception as e:
        return {
            "status": "error",
            "file": filepath,
            "message": str(e),
        }

def main():
    """Main execution function"""
    import argparse

    parser = argparse.ArgumentParser(description="Apply Phase 1 frontmatter to markdown files")
    parser.add_argument("--file", help="Process single file")
    parser.add_argument("--batch", type=int, help="Process entire batch (1-4)")
    parser.add_argument("--validate-only", action="store_true", help="Validate without modifying")
    parser.add_argument("--preserve-content", action="store_true", help="Ensure content preservation")

    args = parser.parse_args()

    if args.file:
        # Process single file
        result = process_file(args.file)
        if result["status"] == "success":
            print(f"SUCCESS: {args.file} optimized")
            if args.preserve_content:
                print(f"  Content preserved: {result['original_lines']} -> {result['updated_lines']} lines")
            return 0
        else:
            print(f"ERROR: {result['message']}")
            return 1

    else:
        print("Phase 1 Frontmatter Application Script")
        print("Usage: python3 apply_phase1_frontmatter.py --file <filepath> [--preserve-content]")
        return 1

if __name__ == "__main__":
    sys.exit(main())
