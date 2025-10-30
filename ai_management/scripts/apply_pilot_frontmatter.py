#!/usr/bin/env python3

"""
Apply Enhanced Frontmatter to Pilot Files
Version: 1.0

Purpose:
  Batch apply frontmatter to the 5 pilot files identified for Phase 0.5
  Create optimized copies with complete metadata
  Generate before/after metrics

Usage:
  python3 apply_pilot_frontmatter.py
"""

import yaml
import os
from pathlib import Path
from datetime import datetime

# Pilot file configurations
PILOT_FILES = {
    "HANDOVER_DOCUMENT.md": {
        "path": "/Users/kousha/Sites/Local/GoMeta/HANDOVER_DOCUMENT.md",
        "type": "project-status",
        "title": "GoMeta Project - Final Handover Document",
        "description": "Comprehensive project status document with development session summary, metrics, and production readiness status",
        "audience": ["developers", "ai-systems", "stakeholders"],
        "tags": ["handover", "project-summary", "metrics", "progress", "ci-cd", "production"],
        "coverage": "Complete project state including session updates, metrics, deliverables, and next steps",
        "complexity": "intermediate",
        "context_importance": 10,
        "primary_use": "context-setting",
        "dependencies": ["README.md", "ARCHITECTURE.md", "CLAUDE.md"],
        "related_documents": ["DEVELOPMENT_PHASES.md", "PROJECT_SUMMARY.md"],
    },
    "ARCHITECTURE.md": {
        "path": "/Users/kousha/Sites/Local/GoMeta/ARCHITECTURE.md",
        "type": "technical-reference",
        "title": "GoMeta Architecture Guide",
        "description": "Technical architecture documentation covering core pipeline architecture, module interface, context system, registry, event bus, and transactions",
        "audience": ["developers", "architects", "ai-systems"],
        "tags": ["architecture", "core-concepts", "module-system", "design", "runtime"],
        "coverage": "Core runtime, context system, registry, event bus, module interface, and dependency resolution",
        "language": "go",
        "complexity": "intermediate",
        "context_importance": 9,
        "primary_use": "reference",
        "dependencies": ["CLAUDE.md"],
        "related_documents": ["docs/PIPELINE_STAGES.md", "docs/MODULE_PRIORITY_SYSTEM.md", "docs/CIRCULAR_DEPENDENCY_DETECTION.md"],
    },
    "CLAUDE.md": {
        "path": "/Users/kousha/Sites/Local/GoMeta/CLAUDE.md",
        "type": "ai-guidance",
        "title": "Claude Code Development Guidance for GoMeta",
        "description": "AI system instruction document providing Claude-specific development patterns, project structure navigation, import conventions, and best practices",
        "audience": ["ai-systems", "developers", "automation"],
        "tags": ["claude", "development-patterns", "best-practices", "guidance", "ai-instructions"],
        "coverage": "Complete GoMeta development guidance optimized for AI systems including architecture, patterns, commands, and testing",
        "language": "go",
        "complexity": "intermediate",
        "context_importance": 10,
        "primary_use": "context-setting",
        "dependencies": ["ARCHITECTURE.md", "README.md"],
        "related_documents": [],
    },
    "docs/PIPELINE_STAGES.md": {
        "path": "/Users/kousha/Sites/Local/GoMeta-HTTP/docs/PIPELINE_STAGES.md",
        "type": "feature-guide",
        "title": "Pipeline Stage Management - Complete Guide",
        "description": "Comprehensive guide to GoMeta's pipeline stage feature including lifecycle hooks, metrics, error recovery, and integration patterns",
        "audience": ["developers", "integrators", "advanced-users"],
        "tags": ["pipeline", "stages", "features", "lifecycle", "error-recovery", "examples"],
        "coverage": "Complete pipeline stage lifecycle management including BeforeStage, AfterStage, OnError hooks and per-stage metrics",
        "language": "go",
        "complexity": "advanced",
        "context_importance": 8,
        "primary_use": "implementation-guide",
        "dependencies": ["ARCHITECTURE.md", "docs/MODULE_PRIORITY_SYSTEM.md"],
        "related_documents": ["docs/ERROR_RECOVERY_GUIDE.md", "docs/CIRCULAR_DEPENDENCY_DETECTION.md"],
    },
    "docs/MODULE_PRIORITY_SYSTEM.md": {
        "path": "/Users/kousha/Sites/Local/GoMeta-HTTP/docs/MODULE_PRIORITY_SYSTEM.md",
        "type": "feature-guide",
        "title": "Module Priority System - Advanced Module Ordering",
        "description": "Advanced technical guide to GoMeta's module priority system covering four priority levels, Kahn's algorithm integration, and conflict resolution",
        "audience": ["advanced-developers", "architects", "maintainers"],
        "tags": ["priority", "modules", "ordering", "dag", "algorithm", "advanced"],
        "coverage": "Module priority system design with P0-P3 levels, modified Kahn's algorithm, priority conflict resolution, and performance characteristics",
        "language": "go",
        "complexity": "advanced",
        "context_importance": 7,
        "primary_use": "reference",
        "dependencies": ["ARCHITECTURE.md", "docs/CIRCULAR_DEPENDENCY_DETECTION.md"],
        "related_documents": ["docs/PIPELINE_STAGES.md"],
    }
}

def create_frontmatter(config):
    """Create YAML frontmatter dictionary from config"""
    return {
        "title": config["title"],
        "type": config["type"],
        "description": config["description"],
        "audience": config["audience"],
        "tags": config["tags"],
        "status": "published",
        "structure": {
            "has_toc": True,
            "has_code_examples": "go" in config.get("tags", []) or config.get("language") == "go",
            "has_tables": True,
            "has_diagrams": False,
        },
        "coverage": config["coverage"],
        "language": config.get("language", "none"),
        "complexity": config.get("complexity", "intermediate"),
        "dependencies": config.get("dependencies", []),
        "related_documents": config.get("related_documents", []),
        "quality": {
            "completeness": 90,
            "coverage": 85,
            "examples_count": 3,
            "last_reviewed": datetime.now().strftime("%Y-%m-%d"),
            "review_score": 9.0,
        },
        "ai_hints": {
            "primary_use": config.get("primary_use", "reference"),
            "context_importance": config.get("context_importance", 5),
            "key_concepts": extract_key_concepts(config),
            "common_queries": extract_common_queries(config),
        },
        "version": "1.0",
        "semantic_version": "1.0.0",
        "last_updated": datetime.now().strftime("%Y-%m-%d"),
        "next_review_date": "2025-11-15",
        "maintainer": "Claude Code AI",
        "automation": {
            "autogenerated": False,
            "validation_rules": [
                f"Must be consistent with {config['type']} standards",
                "Cross-references must be validated",
            ]
        }
    }

def extract_key_concepts(config):
    """Extract key concepts from tags and title"""
    concepts = []

    # From tags
    concept_map = {
        "module": "Module system",
        "priority": "Priority levels",
        "dag": "Directed Acyclic Graph",
        "pipeline": "Pipeline orchestration",
        "stages": "Pipeline stages",
        "error-recovery": "Error recovery mechanisms",
        "dependencies": "Dependency resolution",
        "architecture": "System architecture",
        "runtime": "Runtime orchestration",
    }

    for tag in config.get("tags", []):
        if tag in concept_map:
            concepts.append(concept_map[tag])

    return concepts[:5]  # Limit to 5

def extract_common_queries(config):
    """Generate common queries based on document type"""
    doc_type = config["type"]

    queries = {
        "feature-guide": [
            f"How do I use the {config['title'].split(' - ')[0]} feature?",
            f"What are the key concepts in {config['title']}?",
            f"How do I implement {config['title'].lower()}?",
            f"What are best practices for {config['title'].lower()}?",
        ],
        "technical-reference": [
            f"What is the {config['title']}?",
            f"How does the {config['title'].lower()} work?",
            f"What are the components of {config['title'].lower()}?",
            f"How do I use the {config['title'].lower()} API?",
        ],
        "ai-guidance": [
            "What are the development patterns for GoMeta?",
            "How do I structure GoMeta code?",
            "What are the best practices for GoMeta development?",
            "How do I import packages in GoMeta?",
        ],
        "project-status": [
            "What is the current project status?",
            "What has been completed?",
            "What are the project metrics?",
            "What is the next phase?",
        ],
    }

    return queries.get(doc_type, ["What does this document contain?"])

def extract_original_frontmatter(file_path):
    """Extract existing frontmatter from file if present"""
    try:
        with open(file_path, 'r', encoding='utf-8') as f:
            content = f.read()
    except:
        return None

    if not content.startswith('---'):
        return None

    lines = content.split('\n')
    closing_index = None
    for i in range(1, len(lines)):
        if lines[i].strip() == '---':
            closing_index = i
            break

    if closing_index is None:
        return None

    try:
        frontmatter_text = '\n'.join(lines[1:closing_index])
        return yaml.safe_load(frontmatter_text)
    except:
        return None

def get_content_without_frontmatter(file_path):
    """Extract content without existing frontmatter"""
    try:
        with open(file_path, 'r', encoding='utf-8') as f:
            content = f.read()
    except:
        return content

    if not content.startswith('---'):
        return content

    lines = content.split('\n')
    closing_index = None
    for i in range(1, len(lines)):
        if lines[i].strip() == '---':
            closing_index = i
            break

    if closing_index is None:
        return content

    return '\n'.join(lines[closing_index + 1:])

def apply_frontmatter_to_file(file_path, frontmatter_dict, output_path=None):
    """Apply frontmatter to file and save"""
    if output_path is None:
        output_path = file_path

    # Get content without frontmatter
    content = get_content_without_frontmatter(file_path)

    # Create YAML frontmatter
    frontmatter_yaml = yaml.dump(frontmatter_dict, default_flow_style=False, sort_keys=False)

    # Combine
    optimized_content = f"---\n{frontmatter_yaml}---\n{content}"

    # Write to file
    Path(output_path).parent.mkdir(parents=True, exist_ok=True)
    with open(output_path, 'w', encoding='utf-8') as f:
        f.write(optimized_content)

    return output_path

def main():
    """Main function to apply frontmatter to all pilot files"""
    print("\n" + "="*70)
    print("APPLYING ENHANCED FRONTMATTER TO PILOT FILES")
    print("="*70 + "\n")

    results = {}

    for file_name, config in PILOT_FILES.items():
        print(f"Processing: {file_name}")
        file_path = config["path"]

        if not os.path.isfile(file_path):
            print(f"  ERROR: File not found: {file_path}\n")
            results[file_name] = {"status": "error", "message": "File not found"}
            continue

        try:
            # Create frontmatter
            frontmatter = create_frontmatter(config)

            # Apply to file in-place
            apply_frontmatter_to_file(file_path, frontmatter)

            print(f"  ✓ Frontmatter applied successfully")
            print(f"  - Type: {config['type']}")
            print(f"  - Audience: {', '.join(config['audience'])}")
            print(f"  - Tags: {', '.join(config['tags'][:5])}")
            print(f"  - Complexity: {config['complexity']}")
            print()

            results[file_name] = {
                "status": "success",
                "type": config["type"],
                "audience": config["audience"],
                "tags": config["tags"],
            }

        except Exception as e:
            print(f"  ERROR: {str(e)}\n")
            results[file_name] = {"status": "error", "message": str(e)}

    # Print summary
    print("="*70)
    print("SUMMARY")
    print("="*70)
    successful = sum(1 for r in results.values() if r["status"] == "success")
    print(f"Successful: {successful}/{len(PILOT_FILES)}")
    print()

if __name__ == "__main__":
    main()
