# lms-project

lms-project adalah backend REST API untuk platform e-learning. Project ini menangani registrasi dan login pengguna, pengelolaan kelas/course, topic, materi, quiz, exam, progress belajar, catatan siswa, notifikasi, tim, dan laporan hasil belajar.

Aplikasi ditulis dengan Go, menggunakan Gin sebagai HTTP framework, GORM sebagai ORM, MariaDB/MySQL sebagai database, JWT untuk autentikasi, Supabase Storage untuk file, SMTP untuk OTP email, dan cron job untuk reminder exam.

## Gambaran Singkat

Secara garis besar, lms-project menyediakan API untuk dua peran utama:

- Teacher: membuat course, topic, content, quiz, exam, menambah peserta, melihat hasil quiz/exam, melihat dashboard exam, dan mengelola peserta.
- Student: daftar/login, melihat course, enroll, membaca materi, mengerjakan quiz/exam, melihat progress, mencatat note, dan menerima notifikasi.

Selain itu ada beberapa endpoint publik seperti daftar province/city, pencarian school, daftar team, browse course, dan upcoming exam.

## Teknologi Utama

- Go `1.24.1`
- Gin untuk REST API
- GORM untuk database access dan auto migration
- MariaDB/MySQL sebagai relational database
- JWT untuk access token dan registration session token
- bcrypt untuk password hashing
- Supabase Storage untuk upload gambar/media
- SMTP untuk pengiriman OTP
- robfig/cron untuk scheduler reminder exam
- Docker multi-stage build untuk deployment container

## Struktur Project

```text
.
|-- cmd/app                 # Entry point aplikasi
|-- entity                  # Entity database/GORM model
|-- internal
|   |-- handler/rest        # HTTP handler dan routing Gin
|   |-- repository          # Data access layer
|   `-- service             # Business logic layer
|-- model                   # Request/response DTO dan parameter object
|-- pkg
|   |-- bcrypt              # Password hashing helper
|   |-- config              # Loader env dan konfigurasi database/OAuth
|   |-- constant            # Konstanta role
|   |-- database/mariadb    # Koneksi database dan auto migration
|   |-- errors              # AppError untuk error terstruktur
|   |-- helper              # Helper pagination/question
|   |-- jobs                # Background job periodik
|   |-- jwt                 # JWT creation/validation
|   |-- mail                # SMTP email dan OTP code
|   |-- middleware          # CORS, authentication, authorization
|   |-- response            # Format response API
|   |-- scheduler           # Cron scheduler
|   |-- supabase            # Adapter Supabase Storage
|   |-- utils               # Utility umum
|   `-- validator           # Validator file upload
|-- Dockerfile
|-- go.mod
`-- README.md
```

## Arsitektur Layer

Project ini memakai pola layering yang cukup klasik:

```text
HTTP Client
   |
   v
Gin Router / REST Handler
   |
   v
Service
   |
   v
Repository
   |
   v
GORM + MariaDB
```

### 1. Entry Point

Entry point ada di `cmd/app/main.go`.

Saat aplikasi berjalan, urutannya adalah:

1. Memuat environment variable dari `.env` atau injected environment.
2. Membuka koneksi MariaDB.
3. Menjalankan GORM `AutoMigrate` untuk seluruh entity.
4. Membuat repository, service, middleware, dan REST handler.
5. Menjalankan scheduler reminder exam.
6. Menjalankan background job cleanup expired session.
7. Mount seluruh endpoint dan menjalankan Gin server.

### 2. Handler Layer

Folder `internal/handler/rest` adalah lapisan HTTP.

Tanggung jawab utamanya:

- Mendefinisikan endpoint di `rest.go`.
- Membaca path parameter, query parameter, JSON body, form data, dan file upload.
- Mengambil user login dari context Gin.
- Memanggil service yang sesuai.
- Mengembalikan response melalui `pkg/response`.

Handler tidak menyimpan aturan bisnis utama. Aturan seperti validasi kepemilikan course, pengecekan role teacher, enroll siswa, scoring quiz/exam, dan pemberian EXP berada di service layer.

### 3. Middleware Layer

Folder `pkg/middleware` berisi middleware untuk request lifecycle.

Middleware yang penting:

- `Cors`: membaca `ALLOWED_ORIGINS` dan mengatur CORS.
- `AuthenticateELearningUser`: validasi bearer token, cek session aktif, update last activity, lalu memasukkan `elearning_user` ke context.
- `OptionalAuthenticateELearningUser`: autentikasi opsional untuk endpoint publik yang bisa memberi data berbeda jika user login.
- `OnlyTeacher`: memastikan user e-learning memiliki role `teacher`.
- `AuthenticateUser` dan `OnlyAdmin`: disediakan untuk jalur user/organizer.

### 4. Service Layer

Folder `internal/service` adalah pusat business logic.

Service mengatur:

- Transaction boundary dengan `db.Begin()`, `Commit()`, dan `Rollback()`.
- Validasi aturan bisnis.
- Koordinasi beberapa repository.
- Upload file ke Supabase.
- Pengiriman email OTP.
- Pembuatan token JWT.
- Scoring quiz dan exam.
- Pemberian EXP.
- Pembuatan notifikasi.

Contoh service utama:

- `UserService`: registrasi organizer dengan OTP.
- `ELearningUserService`: registrasi/login/logout student/teacher, session, profile, participant, team, dan bulk import peserta.
- `CourseService`: create/browse/enroll/update/delete course, co-teacher, dan daftar student.
- `TopicService`: create/update/delete/reorder topic dan daftar topic untuk student.
- `ContentService`: materi, content block, progress content, quiz block, dan detail content.
- `QuizService`: konfigurasi quiz, bank soal, attempt, answer, submit, result, dan clear answer.
- `ExamService`: exam, exam code, question bank, attempt, answer, submit, result, dashboard, cheating report, dan tab switch tracking.
- `NotificationService`: notifikasi content/topic baru, reminder exam, unread count, mark read, dan delete.
- `NoteService`: catatan siswa per topic.
- `TeamService`, `SchoolService`, `ProvinceService`, dan `CityService`: data pendukung.

### 5. Repository Layer

Folder `internal/repository` adalah data access layer.

Repository bertanggung jawab untuk:

- Query GORM ke database.
- Create/update/delete entity.
- Preload relasi.
- Query agregasi atau pencarian.
- Operasi many-to-many seperti course enrollment dan course teaching.

Setiap repository didefinisikan sebagai interface lalu diimplementasikan oleh struct repository. Semua repository dirakit di `internal/repository/repository.go` sehingga service dapat menerima dependency yang jelas.

### 6. Entity Layer

Folder `entity` berisi representasi tabel database dengan tag GORM.

Entity penting:

- `ELearningUser`: akun e-learning, role, school, city, profile, status, total EXP, session, attempt, progress, note, course enrollment, dan teaching course.
- `User`: akun organizer.
- `Course`: kelas/course, enrollment code, teacher, enrolled student, topic, exam, dan notification.
- `Topic`: grup materi di dalam course.
- `Content`: materi atau quiz di dalam topic.
- `ContentBlock`: blok konten bertipe `text`, `media`, atau `quiz`.
- `Question` dan `Option`: soal dan pilihan jawaban untuk quiz/exam.
- `QuizConfiguration`, `QuizAttempts`, dan `QuizAnswer`: konfigurasi dan pengerjaan quiz.
- `Exam`, `ExamAttempt`, `ExamAnswer`, `AttemptQuestion`, dan `TabSwitch`: konfigurasi, pengerjaan, hasil, dan anti-cheating exam.
- `ContentProgress` dan `ExpHistory`: progress belajar dan riwayat EXP.
- `Notification`: notifikasi untuk siswa.
- `Note`: catatan siswa per topic.
- `Team` dan `TeamMember`: data tim student.
- `School`, `Province`, dan `City`: data referensi sekolah dan wilayah.
- `OtpCode`, `UserSession`, `ELearningRole`, dan `OrganizerRole`: autentikasi, session, dan role.

Auto migration dijalankan di `pkg/database/mariadb/migrate.go`.

### 7. Model / DTO Layer

Folder `model` berisi struct untuk request, response, dan parameter antar-layer.

Layer ini memisahkan bentuk data API dari entity database. Misalnya:

- `CreateCourseRequest` dan `CourseResponse`
- `CreateExamRequest` dan `ExamResponse`
- `StartQuizResponse`, `SubmitQuizResponse`, dan `ViewQuizResultResponse`
- `NotificationListResponse`
- `GetContentDetailsResponse`

Dengan pemisahan ini, API dapat mengembalikan data yang lebih aman dan rapi tanpa harus mengekspos semua field database.

### 8. Package Pendukung

Folder `pkg` berisi utilitas lintas-layer:

- `pkg/response`: format response sukses/error yang konsisten.
- `pkg/errors`: `AppError` dengan HTTP status code.
- `pkg/jwt`: pembuatan dan validasi JWT.
- `pkg/bcrypt`: hash dan compare password.
- `pkg/mail`: generate OTP dan kirim email lewat SMTP.
- `pkg/supabase`: upload, update, dan delete file di Supabase Storage.
- `pkg/database/mariadb`: koneksi database dan migration.
- `pkg/scheduler`: reminder exam harian.
- `pkg/jobs`: cleanup session setiap satu jam.
- `pkg/helper`: pagination dan helper question.
- `pkg/validator`: validasi file upload.

## Modul Domain

### Authentication dan Session

Registrasi memakai flow OTP:

1. User mengirim email untuk mendapatkan OTP.
2. Server membuat user inactive dan menyimpan OTP.
3. Server mengirim OTP lewat email.
4. User memverifikasi OTP dengan registration session token.
5. User melengkapi profile dan password.
6. Server mengaktifkan akun dan mengembalikan JWT.

Untuk e-learning user, login membuat JWT sekaligus menyimpan session token hash di database. Middleware memvalidasi JWT dan memastikan session masih aktif.

### Course, Topic, dan Content

Teacher membuat course. Course punya enrollment code dan bisa memiliki beberapa teacher melalui relasi `course_teaching`. Student dapat enroll ke course melalui enrollment code.

Di dalam course, teacher membuat topic. Di dalam topic, teacher membuat content. Content dapat berupa:

- `materi`: materi belajar biasa.
- `quiz`: content yang memiliki quiz configuration dan attempt.

Content dapat memiliki beberapa block:

- Text block
- Media block berupa image/video
- Quiz block dengan pertanyaan

Student dapat membuka content, menandai selesai/belum selesai, dan mendapatkan EXP untuk penyelesaian tertentu.

### Quiz

Quiz bisa berada sebagai content bertipe `quiz` atau quiz block di dalam content. Teacher dapat:

- Mengatur konfigurasi quiz.
- Menambahkan soal.
- Mengubah atau menghapus soal.
- Melihat hasil quiz.

Student dapat:

- Memulai quiz.
- Menyimpan jawaban.
- Submit quiz.
- Melihat hasil.
- Melanjutkan attempt aktif.
- Menghapus jawaban soal tertentu.

Soal mendukung tipe `single`, `multiple`, dan `matching`.

### Exam

Exam berada di dalam course dan memiliki `exam_code`. Teacher dapat mengatur:

- Judul dan deskripsi.
- Durasi.
- Passing score.
- Waktu mulai dan selesai.
- Max attempts.
- Jumlah soal yang ditampilkan.
- Random order dan random selection.

Student mengakses exam dengan exam code, memulai attempt, menjawab soal, submit final, dan melihat hasil. Exam juga menyimpan tab switch dan lives untuk mendukung laporan kecurangan/disqualification.

### Notification

Sistem membuat notifikasi untuk siswa ketika:

- Topic baru ditambahkan.
- Content baru tersedia.
- Exam akan dimulai dalam beberapa hari.

Student dapat melihat daftar notifikasi, unread count, mark as read, mark all as read, dan menghapus notifikasi.

### Scheduler dan Background Job

Ada dua proses background:

- Exam reminder scheduler berjalan setiap hari pukul `08:00` timezone `Asia/Jakarta`.
- Session cleanup job berjalan setiap satu jam untuk menghapus session yang sudah expired.

## Endpoint Group

Semua endpoint berada di prefix:

```text
/api/v1
```

Group utama:

- `GET /upcoming-exam`
- `GET /search/school`
- `/province`
- `/city`
- `/teams`
- `/auth`
- `/elearning`
- `/teacher`
- `/student`
- `/courses`

Endpoint publik:

- Province dan city.
- Search school.
- List team.
- Upcoming exam.
- Browse course.
- Auth register/login/logout.

Endpoint teacher memakai:

```text
AuthenticateELearningUser + OnlyTeacher
```

Endpoint student memakai:

```text
AuthenticateELearningUser
```

## Format Response

Response API dibungkus dengan format:

```json
{
  "status": {
    "code": 200,
    "isSuccess": true
  },
  "message": "success message",
  "data": {}
}
```

Jika error:

```json
{
  "status": {
    "code": 400,
    "isSuccess": false
  },
  "message": "error message",
  "data": "optional error detail"
}
```

## Environment Variable

Environment variable yang digunakan project:

```env
ADDRESS=0.0.0.0
PORT=8080

DB_USER=root
DB_PASSWORD=password
DB_HOST=localhost
DB_PORT=3306
DB_NAME=lms-project

JWT_SECRET_KEY=change-me
JWT_EXP_TIME=24

SMTP_HOST=smtp.example.com
SMTP_PORT=587
SMTP_USERNAME=your-email@example.com
SMTP_PASSWORD=your-password

SUPABASE_URL=https://your-project.supabase.co
SUPABASE_TOKEN=your-service-token
SUPABASE_BUCKET=your-bucket

ALLOWED_ORIGINS=http://localhost:3000,http://localhost:5173

GOOGLE_CLIENT_ID=
GOOGLE_CLIENT_SECRET=
GOOGLE_REDIRECT_URL=
```

Catatan: role seperti `student`, `teacher`, dan `organizer` dibaca dari tabel role. Pastikan data role dasar tersedia di database sebelum flow registrasi/login digunakan.

## Menjalankan Project

Install dependency:

```bash
go mod download
```

Jalankan aplikasi:

```bash
go run ./cmd/app
```

Build binary:

```bash
go build -o lms-project ./cmd/app
```

Jalankan dengan Docker:

```bash
docker build -t lms-project .
docker run --env-file .env -p 8080:8080 lms-project
```

## Alur Request Umum

Contoh alur teacher membuat course:

1. Teacher login lewat `/api/v1/auth/login-elearning`.
2. Client mengirim `Authorization: Bearer <token>`.
3. Middleware memvalidasi token dan session.
4. Middleware `OnlyTeacher` memastikan role teacher.
5. Handler membaca request.
6. Service memvalidasi teacher, upload image ke Supabase, membuat course, dan assign teacher.
7. Repository menyimpan data lewat GORM.
8. API mengembalikan response standar.

Contoh alur student mengerjakan exam:

1. Student login.
2. Student mengakses exam dengan `exam_code`.
3. Student memulai exam attempt.
4. Server memilih soal sesuai konfigurasi exam.
5. Student submit jawaban per soal.
6. Student submit final.
7. Service menghitung score, passing status, dan result.
8. Teacher dapat melihat hasil, dashboard, dan laporan tab switch.

## Catatan Pengembangan

- Business logic sebaiknya tetap berada di `internal/service`.
- Query database baru sebaiknya ditempatkan di `internal/repository`.
- Bentuk request/response baru sebaiknya dibuat di `model`.
- Entity database baru sebaiknya ditambahkan ke `entity` dan didaftarkan di `pkg/database/mariadb/migrate.go`.
- Handler sebaiknya hanya menangani parsing request, context user, pemanggilan service, dan response.
- Gunakan `pkg/errors.AppError` agar error dapat dikembalikan dengan HTTP status yang tepat.
