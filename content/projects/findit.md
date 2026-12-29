---
title: "FindIt"
description: "An offline Flutter lost-and-found app for university campuses, with SQLite persistence, bilingual Persian/English RTL support, and a Material 3 light and dark theme."
category: "Mobile app"
stack: ["Flutter", "Dart", "SQLite", "Material 3", "Vazirmatn"]
repo: "https://github.com/Moh4mmadNSZ/Findit"
cover: "assets/projects/findit.webp"
cover_alt: "Concept preview of FindIt showing an English light-theme lost-and-found list beside a Persian RTL dark-theme home screen with report cards, category filters, and a new-report button."
featured: true
order: 2
---

FindIt is a Flutter app for managing lost and found items on a university
campus. Students and staff can report something they lost or found, search
existing reports, view details, and mark an item as recovered once it is back
with its owner. Everything is stored locally, so the app works without an
account, a server, or an internet connection.

## What it does

- **Report and edit items** with a title, type (lost or found), category,
  description, location, date, and an optional photo picked with
  `image_picker`. Required fields, length limits, and future dates are
  validated before saving.
- **Search and filter** reports with live text search across titles and
  descriptions, combined with filters for report type, category, and status.
- **Manage reports** by editing or deleting saved items and marking them as
  recovered, with full details and timestamps on each report.
- **Switch language and theme**: the interface supports Persian and English
  with RTL and LTR layouts, plus light and dark Material 3 themes with a teal
  primary color. The user's choices are remembered between launches.

## Local-first architecture

Reports live in a local SQLite database — `sqflite` on Android and
`sqflite_common_ffi` for Linux and tests — behind a small repository layer
that keeps SQL out of the screens. `shared_preferences` stores the selected
language and theme, and ARB localization files with `flutter_localizations`
and `intl` provide the translated strings. State stays deliberately simple
with `StatefulWidget` and `setState` rather than an extra state-management
dependency. The project targets Flutter 3.50 and Dart 3.14 and bundles the
Vazirmatn typeface for Persian text.

## Stack notes

The app is intentionally local-only: there is no backend, no sign-in, and no
sync between devices. Photos are copied into the app's managed directory so a
report keeps its image even when the original picker file moves.

Source and documentation:
[github.com/Moh4mmadNSZ/Findit](https://github.com/Moh4mmadNSZ/Findit).
