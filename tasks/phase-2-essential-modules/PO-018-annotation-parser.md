# Task: PO-018 - Annotation Parser

**Status**: ⏳ NOT STARTED  
**Priority**: P0 (Critical)  
**Phase**: 2 - Essential Modules  
**Estimated Effort**: 2 days  
**Score**: 0/10

## Overview

Parse special directive comments (@model, @table, @http, @policy) from Go source files.

## Goals

- Extract @model, @table, @http, @policy directives
- Parse key=value pairs from directives
- Validate directive syntax
- Link directives to structs

## Acceptance Criteria

- [ ] All directive types parsed
- [ ] Syntax validation complete
- [ ] Tests with 80%+ coverage

**Dependencies**: PO-016, PO-017
