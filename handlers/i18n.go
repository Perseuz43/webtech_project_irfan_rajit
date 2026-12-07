package handlers

import (
    "encoding/json"
    "net/http"
    "strings"
)

// Languages the site can show. English is the default and is what the templates are written in;
// for Bangla every piece of text that has a translation below is swapped when the page is drawn.
const (
    langKey     = "lang"
    langEnglish = "en"
    langBangla  = "bn"
)

func validLang(l string) bool { return l == langEnglish || l == langBangla }

// currentLang is the language this visitor chose (English until they choose).
func (a *App) currentLang(r *http.Request) string {
    if l := a.Sessions.GetString(r.Context(), langKey); validLang(l) {
        return l
    }
    return langEnglish
}

// tr is the template function {{t .Lang "Dashboard"}}: the Bangla text when the page is in
// Bangla and a translation exists, otherwise the English text itself.
func tr(lang, text string) string {
    if lang == langBangla {
        if s, ok := bangla[text]; ok {
            return s
        }
    }
    return text
}

// LanguageSwitch remembers the chosen language and returns to the page the visitor was on.
func (a *App) LanguageSwitch(w http.ResponseWriter, r *http.Request) {
    lang := r.PostFormValue("lang")
    if !validLang(lang) {
        http.Error(w, "Unknown language", http.StatusBadRequest)
        return
    }
    a.Sessions.Put(r.Context(), langKey, lang)

    next := r.PostFormValue("next")
    if !strings.HasPrefix(next, "/") || strings.HasPrefix(next, "//") || strings.Contains(next, "\\") {
        next = "/"
    }
    http.Redirect(w, r, next, http.StatusSeeOther)
}

// bangla maps an English text to its Bangla translation. Only the exact text is replaced, so
// the English wording in the templates is the "key". A missing entry simply stays English.
var bangla = map[string]string{
    // menu
    "Dashboard": "ড্যাশবোর্ড", "Notices": "নোটিশ", "Directory": "ডিরেক্টরি", "Classes": "শ্রেণি",
    "Students": "শিক্ষার্থী", "Teachers": "শিক্ষক", "Parents": "অভিভাবক", "Attendance": "উপস্থিতি",
    "Exams": "পরীক্ষা", "Grading": "গ্রেডিং", "Fees": "ফি", "Marks": "নম্বর", "Remarks": "মন্তব্য",
    "Timetable": "ক্লাস রুটিন", "Homework": "বাড়ির কাজ", "Calendar": "ক্যালেন্ডার", "Messages": "বার্তা",
    "Birthdays": "জন্মদিন", "My attendance": "আমার উপস্থিতি", "My results": "আমার ফলাফল", "My fees": "আমার ফি",
    "Password": "পাসওয়ার্ড", "Logout": "লগআউট", "Menu": "মেনু",
    // login
    "Welcome back": "আবার স্বাগতম", "Sign in to": "সাইন ইন করুন:", "Username": "ব্যবহারকারীর নাম",
    "Sign in": "সাইন ইন", "Accounts are created by your school administrator.": "অ্যাকাউন্ট স্কুলের প্রশাসক তৈরি করে দেন।",

    // dashboard
    "Hello": "হ্যালো", "What would you like to do today?": "আজ আপনি কী করতে চান?",
    "Welcome! This is your first sign-in.": "স্বাগতম! এটি আপনার প্রথম সাইন-ইন।",
    "Latest notices": "সাম্প্রতিক নোটিশ", "View all": "সব দেখুন", "See all": "সব দেখুন", "All homework": "সব বাড়ির কাজ",
    "Today's lessons": "আজকের ক্লাস", "Full timetable": "সম্পূর্ণ রুটিন", "Homework due soon": "শীঘ্রই জমা দেওয়ার বাড়ির কাজ",
    "Coming up": "আসছে", "Birthdays this week": "এই সপ্তাহের জন্মদিন", "No birthdays this week.": "এই সপ্তাহে কোনো জন্মদিন নেই।",
    "My profile": "আমার প্রোফাইল", "My children": "আমার সন্তান", "School calendar": "স্কুল ক্যালেন্ডার",
    "Student directory": "শিক্ষার্থী ডিরেক্টরি", "Classes and subjects": "শ্রেণি ও বিষয়", "ID cards": "আইডি কার্ড",
    "Academic years": "শিক্ষাবর্ষ", "Audit log": "অডিট লগ", "Backup": "ব্যাকআপ", "Fee reminders": "ফি স্মরণ",
    "Online payments": "অনলাইন পেমেন্ট", "Demo data": "ডেমো ডেটা", "School settings": "স্কুলের সেটিংস",
    "Take attendance": "উপস্থিতি নিন", "Enter marks": "নম্বর দিন", "Report remarks": "রিপোর্ট কার্ডের মন্তব্য",
    "My timetable": "আমার ক্লাস রুটিন", "Attendance report": "উপস্থিতির প্রতিবেদন",

    // buttons and links
    "Add student": "শিক্ষার্থী যোগ করুন", "Import from CSV": "CSV থেকে আমদানি", "Export to CSV": "CSV-এ রপ্তানি",
    "Print ID cards": "আইডি কার্ড প্রিন্ট", "Edit": "সম্পাদনা", "Delete": "মুছুন", "Photo": "ছবি", "ID card": "আইডি কার্ড",
    "Save": "সংরক্ষণ করুন", "Cancel": "বাতিল", "Show": "দেখান", "Hide": "লুকান", "Search this list...": "এই তালিকায় খুঁজুন...",
    "Post homework": "বাড়ির কাজ দিন", "New message": "নতুন বার্তা", "Send message": "বার্তা পাঠান", "Inbox": "ইনবক্স", "Sent": "পাঠানো",
    "Add event": "ইভেন্ট যোগ করুন", "Pay online": "অনলাইনে পরিশোধ", "Pay now": "এখনই পরিশোধ করুন", "Mark as reminded": "স্মরণ করানো হয়েছে",
    "Back up now": "এখনই ব্যাকআপ নিন", "Download backup": "ব্যাকআপ ডাউনলোড", "Filter": "ফিল্টার", "Clear": "মুছে ফেলুন",

    // table headings and labels
    "Roll": "রোল", "Name": "নাম", "Class": "শ্রেণি", "Section": "শাখা", "Guardian": "অভিভাবক", "Phone": "ফোন",
    "Actions": "কার্যক্রম", "Date": "তারিখ", "Status": "অবস্থা", "Amount": "পরিমাণ", "Paid": "পরিশোধিত", "Balance": "বকেয়া",
    "Total": "মোট", "Subject": "বিষয়", "Present": "উপস্থিত", "Absent": "অনুপস্থিত", "Late": "বিলম্বে", "Student": "শিক্ষার্থী",
    "Teacher": "শিক্ষক", "Role": "ভূমিকা", "Title": "শিরোনাম", "Due date": "শেষ তারিখ", "Fee": "ফি", "Exam": "পরীক্ষা",
    "Result": "ফলাফল", "Grade": "গ্রেড", "Period": "পিরিয়ড", "Subject and teacher": "বিষয় ও শিক্ষক", "Subjects": "বিষয়সমূহ",
    "Sunday": "রবিবার", "Monday": "সোমবার", "Tuesday": "মঙ্গলবার", "Wednesday": "বুধবার", "Thursday": "বৃহস্পতিবার", "Friday": "শুক্রবার", "Saturday": "শনিবার",
    "Sun": "রবি", "Mon": "সোম", "Tue": "মঙ্গল", "Wed": "বুধ", "Thu": "বৃহ", "Fri": "শুক্র", "Sat": "শনি",
    "Message": "বার্তা", "Subject line": "বিষয়", "From": "প্রেরক", "To": "প্রাপক", "Search": "খুঁজুন",
    "Students and teachers": "শিক্ষার্থী ও শিক্ষক", "Class timetable": "ক্লাস রুটিন", "Sent messages": "পাঠানো বার্তা",
    "Report card remarks": "রিপোর্ট কার্ডের মন্তব্য", "Online payment": "অনলাইন পেমেন্ট", "Pay online ": "অনলাইনে পরিশোধ",

    // dashboard groups
    "People": "ব্যক্তি ও অ্যাকাউন্ট", "Classes and timetable": "শ্রেণি ও রুটিন", "Attendance and exams": "উপস্থিতি ও পরীক্ষা",
    "Fees and payments": "ফি ও পেমেন্ট", "Communication": "যোগাযোগ", "School and system": "স্কুল ও সিস্টেম",
    "Find a page...": "পেজ খুঁজুন...", "No page matches.": "কোনো পেজ মেলেনি।",
}

// banglaJSON is the dictionary as JSON, for the small script that translates the headings,
// buttons and labels of every other page in the browser.
var banglaJSON = func() string {
    b, _ := json.Marshal(bangla)
    return string(b)
}()
