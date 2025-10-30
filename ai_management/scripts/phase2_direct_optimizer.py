#!/usr/bin/env python3
"""
Phase 2 Direct Optimizer - Process all 181 remaining markdown files
Directly imports and uses apply_phase1_frontmatter module functions
"""

import os
import sys
import json
from pathlib import Path
from datetime import datetime
from collections import defaultdict

# Add scripts directory to path
sys.path.insert(0, "/Users/kousha/Sites/Local/GoMeta/ai_management/scripts")

# Import the actual processing function
try:
    from apply_phase1_frontmatter import process_file, load_schema
except ImportError as e:
    print(f"ERROR: Could not import apply_phase1_frontmatter: {e}")
    sys.exit(1)

REPO_ROOT = "/Users/kousha/Sites/Local/GoMeta"


def discover_remaining_files():
    """Find all markdown files that haven't been optimized yet."""
    files = []

    for root, dirs, filenames in os.walk(REPO_ROOT):
        # Skip excluded directories
        dirs[:] = [d for d in dirs if d not in ['vendor', '.git', 'node_modules', '.tmp', '__pycache__']]

        for filename in filenames:
            if filename.endswith('.md'):
                full_path = os.path.join(root, filename)
                rel_path = full_path.replace(REPO_ROOT + "/", "")

                # Check if already optimized
                try:
                    with open(full_path, 'r') as f:
                        content = f.read()
                        if content.strip().startswith('---') and '---' in content[4:]:
                            continue  # Already optimized
                except:
                    pass

                files.append((rel_path, full_path))

    return sorted(files)


def categorize_by_type(files):
    """Categorize files by type for batch processing."""
    categories = defaultdict(list)

    for rel_path, full_path in files:
        if 'reports/' in rel_path:
            categories['Reports'].append((rel_path, full_path))
        elif 'tasks/phase-1' in rel_path:
            categories['Phase-1-Tasks'].append((rel_path, full_path))
        elif 'tasks/phase-2' in rel_path:
            categories['Phase-2-Tasks'].append((rel_path, full_path))
        elif 'tasks/phase-3' in rel_path:
            categories['Phase-3-Tasks'].append((rel_path, full_path))
        elif 'tasks/phase-4' in rel_path:
            categories['Phase-4-Tasks'].append((rel_path, full_path))
        elif 'tasks/phase-5' in rel_path:
            categories['Phase-5-Tasks'].append((rel_path, full_path))
        elif 'GoMeta-HTTP/' in rel_path:
            categories['GoMeta-HTTP'].append((rel_path, full_path))
        elif 'ai_management/' in rel_path:
            categories['AI-Management'].append((rel_path, full_path))
        elif '.claude/agents/' in rel_path:
            categories['Agent-Definitions'].append((rel_path, full_path))
        else:
            categories['Root-Level'].append((rel_path, full_path))

    return categories


def process_all_files(files):
    """Process all remaining files and collect results."""
    print("\n" + "=" * 80)
    print("PHASE 2 DIRECT OPTIMIZER - Processing 181 Remaining Files")
    print("=" * 80)
    print()

    results = {
        "timestamp": datetime.now().isoformat(),
        "total_files": len(files),
        "processed": 0,
        "successful": 0,
        "failed": 0,
        "errors": [],
        "categories": {}
    }

    # Categorize files
    categories = categorize_by_type(files)

    print(f"Files discovered: {len(files)}")
    print(f"Categories: {len(categories)}")
    print()

    # Process by category for better reporting
    global_processed = 0

    for category_name in sorted(categories.keys()):
        category_files = categories[category_name]
        category_results = {
            "total": len(category_files),
            "successful": 0,
            "failed": 0,
            "files": []
        }

        print(f"\n{'─' * 80}")
        print(f"Category: {category_name} ({len(category_files)} files)")
        print(f"{'─' * 80}")

        for idx, (rel_path, full_path) in enumerate(category_files, 1):
            global_processed += 1

            try:
                # Process the file using the imported function
                result = process_file(full_path)

                if result.get("status") == "success":
                    category_results["successful"] += 1
                    results["successful"] += 1
                    status = "✓"
                else:
                    category_results["failed"] += 1
                    results["failed"] += 1
                    status = "✗"
                    error_msg = result.get("message", "Unknown error")
                    results["errors"].append({
                        "file": rel_path,
                        "error": error_msg
                    })
                    category_results["files"].append({
                        "file": rel_path,
                        "status": "failed",
                        "error": error_msg
                    })
            except Exception as e:
                category_results["failed"] += 1
                results["failed"] += 1
                status = "✗"
                results["errors"].append({
                    "file": rel_path,
                    "error": str(e)
                })
                category_results["files"].append({
                    "file": rel_path,
                    "status": "failed",
                    "error": str(e)
                })

            # Progress reporting
            progress = f"[{global_processed:3d}/{len(files)}]"
            file_display = rel_path[:60].ljust(60)
            print(f"{progress} {status} {file_display}")

        results["processed"] += len(category_files)
        results["categories"][category_name] = category_results

        # Category summary
        print(f"  Summary: {category_results['successful']} successful, {category_results['failed']} failed")

    return results


def print_summary(results):
    """Print final summary."""
    print("\n" + "=" * 80)
    print("PHASE 2 COMPLETION SUMMARY")
    print("=" * 80)
    print()

    print(f"Total files processed:  {results['processed']}")
    print(f"Successfully optimized: {results['successful']}")
    print(f"Failed:                 {results['failed']}")

    if results['processed'] > 0:
        success_rate = 100.0 * results['successful'] / results['processed']
        print(f"Success rate:           {success_rate:.1f}%")

    print()
    print("Results by category:")
    for cat_name in sorted(results['categories'].keys()):
        cat = results['categories'][cat_name]
        print(f"  {cat_name:25} {cat['successful']:3} / {cat['total']:3}")

    if results['errors']:
        print()
        print(f"Errors ({len(results['errors'])}):")
        for error in results['errors'][:10]:
            print(f"  - {error['file']}: {error['error'][:50]}")
        if len(results['errors']) > 10:
            print(f"  ... and {len(results['errors'])-10} more errors")

    print()
    print("=" * 80)


def save_results(results):
    """Save results to JSON file."""
    output_file = os.path.join(REPO_ROOT, "PHASE_2_OPTIMIZATION_RESULTS.json")
    with open(output_file, 'w') as f:
        json.dump(results, f, indent=2)
    print(f"Results saved to: {output_file}")


def main():
    """Main entry point."""
    print("\n[*] Discovering remaining markdown files...")
    files = discover_remaining_files()
    print(f"[✓] Found {len(files)} files to optimize")

    print("\n[*] Processing files...")
    results = process_all_files(files)

    print_summary(results)
    save_results(results)

    # Exit with appropriate code
    sys.exit(0 if results['failed'] == 0 else 1)


if __name__ == "__main__":
    main()
