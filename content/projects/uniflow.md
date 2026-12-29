---
title: "UniFlow"
description: "An offline Flutter desktop app for Linux that manages student registration and records in a local JSON file, with a Persian RTL interface and 69 automated tests."
category: "Desktop app"
stack: ["Flutter", "Dart", "Linux desktop", "JSON", "Vazirmatn"]
repo: "https://github.com/Moh4mmadNSZ/UniFlow"
cover: "assets/projects/uniflow.webp"
cover_alt: "Concept preview of the UniFlow Persian RTL desktop dashboard with statistics cards, a searchable student list, status filters, and a preview of the students.json data file."
featured: true
order: 3
---

UniFlow is a Flutter desktop application for Linux (Ubuntu) that manages
student registration and records entirely on the local machine. It was built
as a university course project around a clear requirement: every change must
be saved to a file and survive closing and reopening the app.

## What it does

- **Student records:** add students with validated fields and duplicate-ID
  checks, show all records, look up a student by student ID, edit details
  (keeping the student ID fixed), and delete after confirmation.
- **Search, filter, and sort:** search by name, major, or student ID; filter
  by academic status and major; sort by student ID, last name in Persian
  alphabetical order, or most recently created.
- **Dashboard statistics:** total students, active, suspended, graduated,
  number of majors, and average GPA, plus creation and last-edit timestamps
  on each record.
- **Data file view:** a dedicated screen shows the path of `students.json`,
  its size, and the raw JSON content.

## Local persistence and architecture

Data is stored in `~/Documents/UniFlow/students.json`. Every change rewrites
the file safely, and a corrupted file is set aside rather than overwritten.
The code is split into layers — models, file storage, repository, service,
and UI — so the service layer owns validation, filtering, and statistics while
the repository and storage handle the in-memory list and JSON file.

The interface is Persian and RTL with the bundled Vazirmatn font, accepts
Persian digits in inputs, and is covered by 69 automated tests. It targets
Flutter 3.50 and Dart 3.14 and runs as a Linux desktop build.

## Limitations

UniFlow is single-user and offline by design. Rewriting the whole JSON file on
each change is appropriate for a few thousand students; beyond that a database
such as SQLite would be a better fit. Dates are Gregorian, and there is no web
build because browser sandboxes cannot write files through `dart:io`.

Source and documentation:
[github.com/Moh4mmadNSZ/UniFlow](https://github.com/Moh4mmadNSZ/UniFlow).
