# School Management System

A web-based school management system built with **Go** for our Web Technology course project.
One program serves the whole school: administrators, teachers, students and parents each log in
and see only what they need.

> Built by Irfan Alam ([@Perseuz43](https://github.com/Perseuz43)) and Rajit ([@WhoisRajit](https://github.com/WhoisRajit)).

## Features

**Administrator**
- Classes, sections and subjects; students, teachers and parents (parents are linked to their children)
- Student photos, printable ID cards, date of birth and a birthdays list
- Import many students at once from a CSV file; export students and the dues report to CSV
- Attendance reports; exams, grading systems, marks entry and report cards (with class position, attendance and teacher remarks)
- Fees, payments, receipts and a dues report
- Notices aimed at everyone, a role or a class, with pinning
- Weekly class timetable (with period times), homework, and a school events calendar
- Academic years: pick the year you are working in from the top bar, and exams, fees and reports follow it
- School name, logo and accent colour; light and dark theme
- Users page: reset passwords, see last logins, unlock locked accounts

**Teacher**: take attendance, enter marks and report card remarks, post homework, see their own timetable, birthdays of their classes.

**Student**: dashboard with today's lessons and homework, attendance, results and report cards, fees, timetable, calendar.

**Parent**: everything about their own children (attendance, results, fees, timetable, homework) and the school calendar.

## Security

- Passwords are stored as **bcrypt** hashes, never as plain text
- Role-based access control: every page checks the role of the logged-in user
- Cross-site form protection (CSRF), safe session cookies, a new session ID at login
- Password rules: at least 8 characters, a letter and a number, and not a common password
- The default admin password must be changed at the first login
- An account is locked for 15 minutes after 5 wrong passwords (an admin can unlock it)

## Tech stack

- **Go** (`net/http`, `html/template`), no web framework
- **SQLite** (a single file, `school.db`) through a pure-Go driver, so no C compiler is needed
- Plain **HTML, CSS and a little JavaScript**

## How to run

1. Install [Go](https://go.dev/dl/) (the version named in `go.mod` or newer).
2. Download the project and open a terminal in its folder.
3. Start it:

       go run main.go

4. Open <http://localhost:8080> in your browser.

The database file `school.db` is created automatically on the first run, and the tables are
created or upgraded each time the program starts.

### First login

| Username | Password |
|---|---|
| `admin` | `admin123` |

On the first login the program asks for a new password before anything else. Create your
classes, then teachers, students and parents.

### Settings (optional environment variables)

| Variable | Default | Meaning |
|---|---|---|
| `PORT` | `8080` | The port the website listens on |
| `DB_PATH` | `school.db` | Where the database file is kept |
| `ADMIN_PASSWORD` | `admin123` | Password of the first admin account (only used when the database is new) |

Example (Windows PowerShell): `$env:PORT="9000"; go run main.go`

## Importing students from a CSV file

Open **Students > Import from CSV**. The first row must name the columns:

    name,roll,class,section,guardian,phone,username,password

`name`, `roll`, `class`, `username` and `password` are required. The class (and section, if
given) must already exist. Either all rows are imported or none, and every problem is listed
with its row number. A ready-made sample is available on the import page.

## Project structure

    main.go         starts the server and lists every route
    config/         settings from environment variables
    database/       SQL table definitions and migrations (SQLite)
    models/         the code that reads and writes the database
    handlers/       one file per feature: reads the request, calls the models, shows a page
    middleware/     login and role checks that run before a handler
    templates/      the HTML pages (Go templates)
    static/         CSS, JavaScript and images

A request travels like this: **URL (`main.go`) -> middleware (is the user allowed?) -> handler -> model (database) -> template (HTML)**.

## Running the tests

    go test ./...

## Screenshots

See [`docs/SCREENSHOTS.md`](docs/SCREENSHOTS.md) for the list of screenshots to add.
