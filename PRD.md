# Problem 1 — PRD: Container Image Vulnerability Scanner Dashboard

## Overview
SecOps teams need a simple way to discover, triage, and track vulnerabilities found in container images used across CI/CD and production clusters. This product surfaces vulnerabilities per image, prioritizes by severity and exploitability, and provides actionable guidance.

## Problem statement
Organizations run thousands of container images. Currently, vulnerability information is scattered across scanning tools. Teams need a unified dashboard to prioritize fixes, reduce mean time to remediation (MTTR), and maintain audit records.

## Goals (MVP)
- Provide a quick view of images by severity (Critical/High/Medium/Low)
- Enable filtering by repository, tag, and last scan date
- Show detailed CVE information and suggested fix (patched image or package update)
- Export findings and support bulk actions (mark accepted risk)

## Non-Goals
- Performing the scans themselves (MVP uses integrations to scanners)
- Automatic patching of images

## Personas
- **DevOps Engineer** — triages daily, fixes images
- **Security Analyst** — audits trends, creates exceptions

## User Stories
- As a DevOps engineer, I want to sort images by number of critical CVEs so I can prioritize.
- As a Security analyst, I want exportable JSON/CSV of findings for compliance.

## Functional Requirements
- Dashboard summary: counts by severity and trend chart (7d)
- Image list: repo, tag, last scan, overall risk score, actions (view details)
- Image detail page: list of CVEs, severity, CVSS v3 score, fix guidance and links
- Filters: repo, tag, severity, date range, scanned-by
- Bulk actions: export, mark accepted

## Non-functional
- Must handle 50k+ images with paginated API and server-side filtering
- Role-based access control for actions
- Audit log for changes

## Success metrics
- Reduce average time-to-remediation for critical vulns to <72 hours
- Decrease # critical vulnerabilities over first 3 months

## Risks & Assumptions
- Assumes scanner integrations can provide normalized JSON
- Assumes users will accept exported CSV/JSON instead of direct SCM PRs in MVP

## Release plan (MVP)
1. Integration + dashboard summary
2. Image listing and detail pages
3. Bulk actions and exports
