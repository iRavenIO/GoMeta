#!/usr/bin/env python3
"""Validate all Phase 2 optimized files."""

import os
import json
import yaml
from pathlib import Path

REPO_ROOT = "/Users/kousha/Sites/Local/GoMeta"
SCHEMA_FILE = os.path.join(REPO_ROOT, "ai_management", "frontmatter_schema.yml")


def validate_frontmatter_yaml(filepath):
    """Validate that frontmatter is valid YAML."""
    try:
        with open(filepath, 'r') as f:
            content = f.read()

        if not content.strip().startswith('---'):
            return False, "No frontmatter found"

        # Extract frontmatter
        parts = content.split('---', 2)
        if len(parts) < 3:
            return False, "Incomplete frontmatter"

        try:
            fm = yaml.safe_load(parts[1])
            if not isinstance(fm, dict):
                return False, "Frontmatter is not a YAML dictionary"
            return True, fm
        except yaml.YAMLError as e:
            return False, f"YAML parse error: {str(e)[:50]}"

    except Exception as e:
        return False, str(e)


def validate_required_fields(frontmatter, filepath):
    """Validate that required fields are present."""
    required = ['title', 'type', 'description', 'status']
    missing = []

    for field in required:
        if field not in frontmatter:
            missing.append(field)

    if missing:
        return False, f"Missing fields: {', '.join(missing)}"

    return True, frontmatter


def main():
    """Validate all Phase 2 files."""
    print("\n" + "=" * 80)
    print("PHASE 2 FRONTMATTER VALIDATION")
    print("=" * 80)
    print()

    # Find all markdown files with frontmatter
    files_to_validate = []

    for root, dirs, filenames in os.walk(REPO_ROOT):
        dirs[:] = [d for d in dirs if d not in ['vendor', '.git', 'node_modules', '.tmp']]

        for filename in filenames:
            if filename.endswith('.md'):
                full_path = os.path.join(root, filename)
                rel_path = full_path.replace(REPO_ROOT + "/", "")

                # Check if it has frontmatter
                try:
                    with open(full_path, 'r') as f:
                        content = f.read()
                        if content.strip().startswith('---'):
                            files_to_validate.append((rel_path, full_path))
                except:
                    pass

    print(f"Total files with frontmatter: {len(files_to_validate)}")
    print()

    # Validate each file
    valid_count = 0
    invalid_count = 0
    errors = []

    for idx, (rel_path, full_path) in enumerate(sorted(files_to_validate), 1):
        # Validate YAML
        yaml_valid, yaml_result = validate_frontmatter_yaml(full_path)

        if not yaml_valid:
            invalid_count += 1
            errors.append((rel_path, yaml_result))
            status = "✗"
        else:
            # Validate required fields
            fields_valid, fields_result = validate_required_fields(yaml_result, full_path)

            if not fields_valid:
                invalid_count += 1
                errors.append((rel_path, fields_result))
                status = "✗"
            else:
                valid_count += 1
                status = "✓"

        # Progress reporting (every 20 files)
        if idx % 20 == 0 or idx == len(files_to_validate):
            print(f"[{idx:3d}/{len(files_to_validate)}] {status} {rel_path[:60].ljust(60)}")

    print()
    print("=" * 80)
    print("VALIDATION SUMMARY")
    print("=" * 80)
    print(f"Total files validated:  {len(files_to_validate)}")
    print(f"Valid:                  {valid_count}")
    print(f"Invalid:                {invalid_count}")

    if len(files_to_validate) > 0:
        success_rate = 100.0 * valid_count / len(files_to_validate)
        print(f"Success rate:           {success_rate:.1f}%")

    if errors:
        print()
        print(f"Errors ({len(errors)}):")
        for rel_path, error in errors[:10]:
            print(f"  - {rel_path}: {error}")
        if len(errors) > 10:
            print(f"  ... and {len(errors)-10} more errors")

    print()
    print("=" * 80)

    # Return success/failure
    return 0 if invalid_count == 0 else 1


if __name__ == "__main__":
    exit(main())
