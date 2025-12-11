---
description: "Task list for feature 004-tutorial-blog: Tutorial and Blog Guide"
---

# Tasks: Tutorial and Blog Guide

**Input**: Design documents from `/specs/004-tutorial-blog/`
**Prerequisites**: plan.md, spec.md, research.md, data-model.md
**Tests**: Manual verification (following the tutorial steps) as per plan.

**Organization**: Tasks are grouped by user story to enable independent implementation and testing.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel
- **[Story]**: [US1] or [US2]
- Includes exact file paths

## Phase 1: Setup

**Purpose**: Project initialization and structure for documentation.

- [x] T001 Create documentation directory structure `docs/`
- [x] T002 [P] Create empty file `docs/tutorial.md`
- [x] T003 [P] Create empty file `docs/blog_post.md`

---

## Phase 2: Foundational

**Purpose**: Core content structure definitions (Outlines).

**⚠️ CRITICAL**: Must define the outlines before filling content.

- [x] T004 Add outline headers to `docs/tutorial.md` (Introduction, Part 1-4, Conclusion)
- [x] T005 Add outline headers to `docs/blog_post.md` (Title, Why, Architecture, Highlights, CTA)

**Checkpoint**: Files exist with correct structure.

---

## Phase 3: User Story 1 - Developer Follows Step-by-Step Tutorial (Priority: P1) 🎯 MVP

**Goal**: A complete, step-by-step guide to building the Login Attendee system.
**Independent Test**: A developer follows the guide and successfully builds the system.

### Implementation for User Story 1

- [x] T006 [US1] Write "Introduction" and "Prerequisites" sections in `docs/tutorial.md` (MUST list specific tested versions for Go, .NET, Docker)
- [x] T007 [US1] Write "Part 1: The Contract" section (Proto explanation & generation) in `docs/tutorial.md`
- [x] T008 [US1] Write "Part 2: The Server" section (Go structure, Docker DB setup) in `docs/tutorial.md`
- [x] T009 [US1] Write "Part 3: The Client" section (C# WPF setup, Windows only note) in `docs/tutorial.md`
- [x] T010 [US1] Write "Part 4: Security" section (TLS generation & config) in `docs/tutorial.md`
- [x] T011 [US1] Write "Conclusion & Next Steps" section in `docs/tutorial.md`

**Checkpoint**: `tutorial.md` is complete and reviewable.

---

## Phase 4: User Story 2 - Reader Consumes Blog Post Overview (Priority: P2)

**Goal**: A high-level architectural overview to "sell" the tutorial.
**Independent Test**: Review the blog post for coverage of key components.

### Implementation for User Story 2

- [x] T012 [P] [US2] Write "The Why" section (gRPC vs REST, Go, WPF) in `docs/blog_post.md`
- [x] T013 [P] [US2] Write "Architecture" section (Diagram description/mermaid) in `docs/blog_post.md`
- [x] T014 [P] [US2] Write "Key Highlights" section (Proto-first, Security) in `docs/blog_post.md`
- [x] T015 [P] [US2] Write "Call to Action" section (Link to tutorial) in `docs/blog_post.md`

**Checkpoint**: `blog_post.md` is complete and reviewable.

---

## Phase 5: Polish & Cross-Cutting Concerns

**Purpose**: Improvements and verification.

- [x] T016 Verify `tutorial.md` commands against actual project commands
- [x] T017 Proofread `docs/tutorial.md` and `docs/blog_post.md` for clarity and formatting

---

## Dependencies & Execution Order

### Phase Dependencies
- **Setup (Phase 1)**: No dependencies.
- **Foundational (Phase 2)**: Depends on Setup.
- **User Stories (Phase 3+)**: Depend on Foundational.
- **Polish**: Depends on User Stories.

### User Story Dependencies
- **US1**: Independent.
- **US2**: Independent (can link to US1 even if US1 isn't finished, but better if it is).

### Parallel Opportunities
- T002 and T003 can be parallel.
- T012, T013, T014, T015 can be written in any order or parallel.

---

## Implementation Strategy

### MVP First (User Story 1 Only)
1. Complete Setup & Foundational.
2. Complete US1 (The Tutorial).
3. Validate by following the tutorial.

### Full Delivery
1. Complete MVP.
2. Complete US2 (The Blog Post).
3. Polish and Publish.
