package models

import (
    "database/sql"
    "errors"
    "fmt"
    "strings"
    "time"
)

// DemoPassword is the password of every demo account.
const DemoPassword = "Demo@2026"

var ErrDemoNotEmpty = errors.New("demo data can only be loaded into an empty school")

// DemoPossible says whether the school is still empty (no classes, students or teachers), which
// is the only time demo data may be loaded, so it can never mix with real records.
func DemoPossible(db *sql.DB) (bool, error) {
    var n int
    err := db.QueryRow(`SELECT (SELECT COUNT(*) FROM classes) + (SELECT COUNT(*) FROM students)
        + (SELECT COUNT(*) FROM teachers) + (SELECT COUNT(*) FROM parents)`).Scan(&n)
    return n == 0, err
}

type demoStudent struct {
    name, guardian, phone string
}

// the demo school: three classes with six students each
var demoClasses = []struct {
    name     string
    sections []string
    students []demoStudent
}{
    {"Class 6", []string{"A", "B"}, []demoStudent{
        {"Rahim Uddin", "Karim Uddin", "01711000001"}, {"Nusrat Jahan", "Abdul Jahan", "01711000002"},
        {"Tanvir Ahmed", "Salma Ahmed", "01711000003"}, {"Farhana Akter", "Jamal Akter", "01711000004"},
        {"Imran Hossain", "Nurul Hossain", "01711000005"}, {"Sadia Islam", "Rafiq Islam", "01711000006"},
    }},
    {"Class 7", []string{"A", "B"}, []demoStudent{
        {"Mehedi Hasan", "Anwar Hasan", "01811000001"}, {"Tasnia Rahman", "Mizanur Rahman", "01811000002"},
        {"Arif Chowdhury", "Delwar Chowdhury", "01811000003"}, {"Mim Sultana", "Shahidul Alam", "01811000004"},
        {"Rakib Khan", "Sirajul Khan", "01811000005"}, {"Jannat Ferdous", "Kamal Ferdous", "01811000006"},
    }},
    {"Class 8", []string{"A"}, []demoStudent{
        {"Sabbir Ahmed", "Fazlul Ahmed", "01911000001"}, {"Nabila Karim", "Golam Karim", "01911000002"},
        {"Shuvo Das", "Bimal Das", "01911000003"}, {"Rima Begum", "Hafiz Uddin", "01911000004"},
        {"Fahim Reza", "Masud Reza", "01911000005"}, {"Anika Tabassum", "Habibur Rahman", "01911000006"},
    }},
}

var demoSubjects = []string{"Bangla", "English", "Mathematics", "Science", "Social Science"}

// one teacher per subject; each teaches that subject in every class
var demoTeachers = []struct{ name, subject, qualification string }{
    {"Rafiqul Islam", "Bangla", "M.A. in Bangla"},
    {"Salma Khatun", "English", "M.A. in English"},
    {"Abdul Karim", "Mathematics", "M.Sc. in Mathematics"},
    {"Nasrin Sultana", "Science", "M.Sc. in Physics"},
    {"Habib Rahman", "Social Science", "M.S.S."},
}

// DemoUsername turns "Rahim Uddin" into "rahim.uddin".
func DemoUsername(name string) string {
    return strings.ToLower(strings.Join(strings.Fields(name), "."))
}

// demoIDs remembers what was created so the activity part can use it.
type demoIDs struct {
    classes  map[string]int         // class name -> id
    sections map[string]int         // "Class 6/A" -> id
    subjects map[string]int         // "Class 6/Bangla" -> id
    students map[string]int         // student name -> id
    studentClass map[string]string  // student name -> class name
    teachers map[string]int         // subject -> teacher id
    teacherUsers map[string]int     // subject -> the teacher's user id
}

// SeedDemo fills an empty school with a small, realistic example: classes, subjects, teachers,
// students and parents (all with the password DemoPassword), and then a term of activity.
func SeedDemo(db *sql.DB) error {
    possible, err := DemoPossible(db)
    if err != nil {
        return err
    }
    if !possible {
        return ErrDemoNotEmpty
    }
    hash, err := hashPassword(DemoPassword)
    if err != nil {
        return err
    }

    tx, err := db.Begin()
    if err != nil {
        return err
    }
    defer tx.Rollback()

    ids, err := seedDemoPeople(tx, hash)
    if err != nil {
        return err
    }
    if err := seedDemoActivity(tx, ids, time.Now()); err != nil {
        return err
    }
    return tx.Commit()
}

func newDemoUser(tx *sql.Tx, hash, username, role string) (int64, error) {
    res, err := tx.Exec("INSERT INTO users (username, password_hash, role) VALUES (?, ?, ?)", username, hash, role)
    if err != nil {
        return 0, err
    }
    return res.LastInsertId()
}

func seedDemoPeople(tx *sql.Tx, hash string) (*demoIDs, error) {
    ids := &demoIDs{
        classes: map[string]int{}, sections: map[string]int{}, subjects: map[string]int{},
        students: map[string]int{}, studentClass: map[string]string{}, teachers: map[string]int{},
        teacherUsers: map[string]int{},
    }
    insert := func(query string, args ...any) (int, error) {
        res, err := tx.Exec(query, args...)
        if err != nil {
            return 0, err
        }
        id, err := res.LastInsertId()
        return int(id), err
    }

    // classes, sections, subjects
    for _, c := range demoClasses {
        cid, err := insert("INSERT INTO classes (name) VALUES (?)", c.name)
        if err != nil {
            return nil, err
        }
        ids.classes[c.name] = cid
        for _, s := range c.sections {
            sid, err := insert("INSERT INTO sections (class_id, name) VALUES (?, ?)", cid, s)
            if err != nil {
                return nil, err
            }
            ids.sections[c.name+"/"+s] = sid
        }
        for _, sub := range demoSubjects {
            sid, err := insert("INSERT INTO subjects (class_id, name) VALUES (?, ?)", cid, sub)
            if err != nil {
                return nil, err
            }
            ids.subjects[c.name+"/"+sub] = sid
        }
    }

    // teachers, each teaching one subject in every class
    for _, t := range demoTeachers {
        uid, err := newDemoUser(tx, hash, DemoUsername(t.name), "teacher")
        if err != nil {
            return nil, err
        }
        tid, err := insert("INSERT INTO teachers (user_id, name, phone, qualification) VALUES (?, ?, ?, ?)",
            uid, t.name, "01700000000", t.qualification)
        if err != nil {
            return nil, err
        }
        ids.teachers[t.subject] = tid
        ids.teacherUsers[t.subject] = int(uid)
        for _, c := range demoClasses {
            if _, err := tx.Exec("INSERT INTO teacher_subjects (teacher_id, subject_id) VALUES (?, ?)",
                tid, ids.subjects[c.name+"/"+t.subject]); err != nil {
                return nil, err
            }
        }
    }

    // students (sections alternate), and one parent account per student's guardian
    for _, c := range demoClasses {
        for i, s := range c.students {
            uid, err := newDemoUser(tx, hash, DemoUsername(s.name), "student")
            if err != nil {
                return nil, err
            }
            section := c.sections[i%len(c.sections)]
            stuID, err := insert(`INSERT INTO students (user_id, name, roll, class_id, section_id, guardian_name, phone)
                VALUES (?, ?, ?, ?, ?, ?, ?)`, uid, s.name, i+1, ids.classes[c.name], ids.sections[c.name+"/"+section], s.guardian, s.phone)
            if err != nil {
                return nil, err
            }
            ids.students[s.name] = stuID
            ids.studentClass[s.name] = c.name

            // parents are created for the first four students of each class
            if i < 4 {
                puid, err := newDemoUser(tx, hash, "p."+DemoUsername(s.guardian), "parent")
                if err != nil {
                    return nil, err
                }
                pid, err := insert("INSERT INTO parents (user_id, name, phone) VALUES (?, ?, ?)", puid, s.guardian, s.phone)
                if err != nil {
                    return nil, err
                }
                if _, err := tx.Exec("INSERT INTO parent_students (parent_id, student_id) VALUES (?, ?)", pid, stuID); err != nil {
                    return nil, err
                }
            }
        }
    }
    return ids, nil
}

// ymd formats a date the way the database stores it.
func ymd(t time.Time) string { return t.Format("2006-01-02") }

// seedDemoActivity adds a term of school life, dated around today so the dashboards, the
// calendar and the birthday list all have something to show.
func seedDemoActivity(tx *sql.Tx, ids *demoIDs, now time.Time) error {
    today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
    stamp := now.Format("2006-01-02 15:04")
    exec := func(query string, args ...any) (int, error) {
        res, err := tx.Exec(query, args...)
        if err != nil {
            return 0, err
        }
        id, err := res.LastInsertId()
        return int(id), err
    }

    // the academic year
    year := today.Year()
    if _, err := exec("INSERT INTO academic_years (name, start_date, end_date, is_current) VALUES (?, ?, ?, 1)",
        fmt.Sprint(year), fmt.Sprintf("%d-01-01", year), fmt.Sprintf("%d-12-31", year)); err != nil {
        return err
    }

    // fees: two past bills (mostly paid, some overdue) and an upcoming exam fee
    methods := []string{"cash", "mobile", "bank"}
    for ci, c := range demoClasses {
        base := 1500 + ci*200
        bills := []struct {
            name string
            due  time.Time
            amt  int
        }{
            {"Tuition fee - " + today.AddDate(0, -2, 0).Format("January"), time.Date(today.Year(), today.Month()-2, 10, 0, 0, 0, 0, today.Location()), base},
            {"Tuition fee - " + today.AddDate(0, -1, 0).Format("January"), time.Date(today.Year(), today.Month()-1, 10, 0, 0, 0, 0, today.Location()), base},
            {"Exam fee", time.Date(today.Year(), today.Month()+1, 10, 0, 0, 0, 0, today.Location()), 500},
        }
        for bi, b := range bills {
            feeID, err := exec("INSERT INTO fees (name, amount, due_date, class_id, created_at) VALUES (?, ?, ?, ?, ?)",
                b.name, b.amt, ymd(b.due), ids.classes[c.name], stamp)
            if err != nil {
                return err
            }
            for si, s := range c.students {
                chargeID, err := exec("INSERT INTO charges (fee_id, student_id, amount) VALUES (?, ?, ?)", feeID, ids.students[s.name], b.amt)
                if err != nil {
                    return err
                }
                paid := 0
                switch bi {
                case 0:
                    if si != 4 {
                        paid = b.amt
                    }
                case 1:
                    if si%2 == 0 {
                        paid = b.amt
                    } else if si == 1 {
                        paid = b.amt / 2
                    }
                }
                if paid > 0 {
                    if _, err := exec(`INSERT INTO payments (charge_id, amount, paid_date, method, note, created_at)
                        VALUES (?, ?, ?, ?, '', ?)`, chargeID, paid, ymd(b.due.AddDate(0, 0, -si)), methods[(si+bi)%3], stamp); err != nil {
                        return err
                    }
                }
            }
        }
    }

    // a finished, published exam with marks, and an upcoming exam
    for ci, c := range demoClasses {
        classID := ids.classes[c.name]
        examDate := today.AddDate(0, 0, -28)
        examID, err := exec("INSERT INTO exams (class_id, name, exam_date, published) VALUES (?, ?, ?, 1)", classID, "Half-yearly exam", ymd(examDate))
        if err != nil {
            return err
        }
        nextID, err := exec("INSERT INTO exams (class_id, name, exam_date, published) VALUES (?, ?, ?, 0)", classID, "Annual exam", ymd(today.AddDate(0, 0, 40)))
        if err != nil {
            return err
        }
        for subi, sub := range demoSubjects {
            subjectID := ids.subjects[c.name+"/"+sub]
            for _, e := range []int{examID, nextID} {
                if _, err := exec("INSERT INTO exam_subjects (exam_id, subject_id, full_marks) VALUES (?, ?, 100)", e, subjectID); err != nil {
                    return err
                }
            }
            for si, s := range c.students {
                mark := 38 + (si*17+subi*11+ci*5)%58
                if ci == 1 && si == 5 && sub == "Mathematics" {
                    mark = 28 // one failing mark, so a report card shows that too
                }
                if _, err := exec("INSERT INTO marks (exam_id, subject_id, student_id, marks) VALUES (?, ?, ?, ?)",
                    examID, subjectID, ids.students[s.name], mark); err != nil {
                    return err
                }
            }
        }
        remarks := []string{"Excellent work. Keep it up!", "Good effort. A little more practice in Mathematics will help.", "Very polite and hard-working."}
        for si := 0; si < 3; si++ {
            if _, err := exec("INSERT INTO report_remarks (exam_id, student_id, remark) VALUES (?, ?, ?)",
                examID, ids.students[c.students[si].name], remarks[si]); err != nil {
                return err
            }
        }
    }

    // attendance for the last 20 school days (Sunday to Thursday)
    var days []time.Time
    for d := today.AddDate(0, 0, -1); len(days) < 20; d = d.AddDate(0, 0, -1) {
        if wd := d.Weekday(); wd != time.Friday && wd != time.Saturday {
            days = append(days, d)
        }
    }
    for _, c := range demoClasses {
        for si, s := range c.students {
            for di, d := range days {
                status := "present"
                switch k := si*7 + di*3; {
                case k%17 == 0:
                    status = "absent"
                case k%11 == 0:
                    status = "late"
                }
                if _, err := exec("INSERT INTO attendance (student_id, date, status) VALUES (?, ?, ?)",
                    ids.students[s.name], ymd(d), status); err != nil {
                    return err
                }
            }
        }
    }

    // notices
    notices := []struct {
        title, body, audience, class string
        pinned                       int
    }{
        {"Welcome to the new term", "We wish all students and parents a successful term. Classes run from Sunday to Thursday, 8:00 am to 12:20 pm.", "all", "", 1},
        {"Parent-teacher meeting", "Parents are invited to meet the class teachers to talk about the half-yearly results. Please bring the report card.", "parent", "", 0},
        {"Science fair preparation", "Class 7 students should bring their project ideas to the next Science class.", "class", "Class 7", 0},
        {"Staff meeting", "All teachers: staff meeting after the last period on Thursday in the common room.", "teacher", "", 0},
    }
    for _, n := range notices {
        var classID any
        if n.class != "" {
            classID = ids.classes[n.class]
        }
        if _, err := exec("INSERT INTO notices (title, body, audience, class_id, pinned, created_at) VALUES (?, ?, ?, ?, ?, ?)",
            n.title, n.body, n.audience, classID, n.pinned, stamp); err != nil {
            return err
        }
    }

    // calendar events
    events := []struct{ title, kind, start, end, details string }{
        {"International Mother Language Day", "holiday", fmt.Sprintf("%d-02-21", year), fmt.Sprintf("%d-02-21", year), ""},
        {"Independence Day", "holiday", fmt.Sprintf("%d-03-26", year), fmt.Sprintf("%d-03-26", year), ""},
        {"Victory Day", "holiday", fmt.Sprintf("%d-12-16", year), fmt.Sprintf("%d-12-16", year), ""},
        {"Parent-teacher meeting", "meeting", ymd(today.AddDate(0, 0, 9)), ymd(today.AddDate(0, 0, 9)), "In the school hall, 10:00 am."},
        {"Science fair", "event", ymd(today.AddDate(0, 0, 14)), ymd(today.AddDate(0, 0, 15)), "Projects by Classes 6 to 8."},
        {"Annual sports day", "event", ymd(today.AddDate(0, 0, 21)), ymd(today.AddDate(0, 0, 21)), "Bring the PE kit and a water bottle."},
    }
    for _, e := range events {
        if _, err := exec("INSERT INTO events (title, kind, start_date, end_date, details) VALUES (?, ?, ?, ?, ?)",
            e.title, e.kind, e.start, e.end, e.details); err != nil {
            return err
        }
    }

    // homework from the subject teachers
    homework := []struct{ subject, title, details string; days int }{
        {"Mathematics", "Exercise 3.2, questions 1 to 8", "Show every step of your working.", 3},
        {"English", "Write a paragraph about your hometown", "At least 8 sentences. Use the present tense.", 5},
        {"Bangla", "Read chapter 4 and write a summary", "", 2},
    }
    for _, c := range demoClasses {
        for _, h := range homework {
            if _, err := exec(`INSERT INTO homework (class_id, subject_id, title, details, due_date, posted_by)
                VALUES (?, ?, ?, ?, ?, ?)`, ids.classes[c.name], ids.subjects[c.name+"/"+h.subject], h.title, h.details,
                ymd(today.AddDate(0, 0, h.days)), ids.teacherUsers[h.subject]); err != nil {
                return err
            }
        }
    }

    // timetable: Sunday to Thursday, five periods; classes are shifted so a teacher is never
    // in two classes at once
    clocks := [][2]string{{"08:00", "08:45"}, {"08:50", "09:35"}, {"09:40", "10:25"}, {"10:45", "11:30"}, {"11:35", "12:20"}}
    for p, t := range clocks {
        if _, err := exec("INSERT INTO timetable_periods (period, start_time, end_time) VALUES (?, ?, ?)", p+1, t[0], t[1]); err != nil {
            return err
        }
    }
    for ci, c := range demoClasses {
        for day := 0; day <= 4; day++ {
            for p := 0; p < 5; p++ {
                subject := demoSubjects[(day+p+ci)%len(demoSubjects)]
                if _, err := exec(`INSERT INTO timetable_slots (class_id, day, period, subject_id, teacher_id) VALUES (?, ?, ?, ?, ?)`,
                    ids.classes[c.name], day, p+1, ids.subjects[c.name+"/"+subject], ids.teachers[subject]); err != nil {
                    return err
                }
            }
        }
    }

    // dates of birth: spread over the year, with two birthdays coming up this week
    for ci, c := range demoClasses {
        for si, s := range c.students {
            dob := time.Date(today.Year()-12-ci, time.Month(1+(si*5+ci*3)%12), 1+(si*7+ci*4)%28, 0, 0, 0, 0, today.Location())
            if ci == 0 && si == 0 {
                dob = today.AddDate(-12, 0, 3)
            }
            if ci == 1 && si == 1 {
                dob = today.AddDate(-13, 0, 6)
            }
            if _, err := exec("INSERT INTO student_details (student_id, dob) VALUES (?, ?)", ids.students[s.name], ymd(dob)); err != nil {
                return err
            }
        }
    }
    return nil
}
