package repository

import (
	"database/sql"
	"fmt"
	"koperasi_gerai/internal/models"
	"time"
)

type UserRepository interface {
	FindAll() ([]models.FindAllStruct, error)
	SearchUsers(params models.UserQueryParams) ([]models.User, int64, error)
	GetUnverifiedUsers() ([]models.User, error)
	VerifyUser(userID int) error
	GetDashboardStats() (models.DashboardStats, error)
	UpdateVerification(userID int, status string, reason string) error
	UpdateUser(userID int, req models.UpdateProfileRequest) error
	FindUserByID(id int) (*models.User, error)
}

type userRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) UserRepository {
	return &userRepository{db}
}

func (r *userRepository) FindAll() ([]models.FindAllStruct, error) {
	// 1. Tulis Query SELECT (Sebutkan semua kolom!)
	// Jangan lupa filter "WHERE deleted_at IS NULL" untuk support Soft Delete
	query := `
        SELECT 
            id, id_member, google_uid, name, email, 
            nik, gender,   
            is_verified, rejected_reason, 
            profile_picture, google_picture, 
            active_as, 
            created_at, updated_at, deleted_at
        FROM users
        WHERE deleted_at IS NULL
    `

	// 2. Eksekusi Query
	// Gunakan r.db.Query (bukan QueryRow) karena hasilnya banyak baris
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	// Wajib di-close untuk mencegah memory leak
	defer rows.Close()

	var users []models.FindAllStruct

	// 3. Looping Hasil (Iterasi per baris)
	for rows.Next() {
		var user models.FindAllStruct

		// 4. Scan ke Field Struct
		// URUTAN DI SINI HARUS SAMA PERSIS DENGAN URUTAN SELECT DI ATAS! ⚠️
		err := rows.Scan(
			&user.ID,
			&user.IDMember,  // Pointer (*string)
			&user.GoogleUID, // Pointer (*string)
			&user.Name,
			&user.Email,
			&user.NIK, // Pointer (*string)
			&user.Gender,
			&user.IsVerified,
			&user.RejectedReason,
			&user.ProfilePicture,
			&user.GooglePicture,
			&user.ActiveAs,
			&user.CreatedAt,
			&user.UpdatedAt,
			&user.DeletedAt, // gorm.DeletedAt support Scan (mirip sql.NullTime)
		)

		if err != nil {
			fmt.Println(err)
			return nil, err
		}

		// Masukkan ke slice
		users = append(users, user)
	}

	// 5. Cek Error Iterasi
	if err = rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}

func (r *userRepository) SearchUsers(params models.UserQueryParams) ([]models.User, int64, error) {
	var users []models.User
	var total int64

	// --- 1. MEMBANGUN QUERY DINAMIS (Builder Pattern) ---
	// Kita mulai dengan base query (ingat Soft Delete)
	baseQuery := "FROM users WHERE deleted_at IS NULL"
	var args []interface{} // Penampung argumen untuk tanda tanya (?)

	// A. Filter Status (IsVerified)
	if params.IsVerified != "" {
		baseQuery += " AND is_verified = ?"
		args = append(args, params.IsVerified)
	}

	// B. Logic SEARCH (Complex OR)
	if params.Search != "" {
		likeQuery := "%" + params.Search + "%"
		exactQuery := params.Search

		// Kita bungkus dengan kurung (...) agar logika AND dan OR tidak bentrok
		baseQuery += ` AND (
            name LIKE ? OR 
            email LIKE ? OR 
            id_member = ? OR 
            nik = ? OR 
            phone_number LIKE ? OR 
            CAST(id AS CHAR) = ?
        )`

		// Masukkan argumen sesuai urutan tanda tanya (?) di atas
		args = append(args,
			likeQuery,  // name
			likeQuery,  // email
			exactQuery, // id_member (biasanya exact match)
			exactQuery, // nik (exact match)
			likeQuery,  // phone_number
			exactQuery, // id (cast as char)
		)
	}

	// --- 2. HITUNG TOTAL (COUNT) ---
	// Kita pakai baseQuery yang sudah dibangun tadi agar filternya sama
	countQuery := "SELECT COUNT(*) " + baseQuery

	// Eksekusi query count
	err := r.db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// --- 3. SORTING ---
	// HATI-HATI: 'ORDER BY' tidak bisa pakai parameter (?), jadi harus string concatenation.
	// Pastikan params.SortBy divalidasi/whitelist di Service agar tidak kena SQL Injection.
	orderClause := " ORDER BY created_at DESC" // Default
	if params.SortBy != "" {
		// Contoh sederhana, asumsikan input aman atau validasi di level service
		orderClause = " ORDER BY " + params.SortBy
	}

	// --- 4. PAGINATION ---
	limitClause := " LIMIT ? OFFSET ?"
	offset := (params.Page - 1) * params.Limit

	// Kita butuh slice args baru untuk query data, karena ketambahan limit & offset
	dataArgs := append(args, params.Limit, offset)

	// --- 5. EKSEKUSI DATA QUERY ---
	// Tulis kolom lengkap seperti di FindAll
	selectColumns := `
        SELECT 
            id, id_member, google_uid, name, email, 
            npwp, nik, place_of_birth, birth, gender, 
            address, pos_code, religion, marital_status, job, 
            citizenship, active_period, blood_type, phone_number, 
            is_verified, rejected_reason, register_location, register_ip, 
            ktp_picture, profile_picture, google_picture, 
            last_education, active_as, mother_name, 
            created_at, updated_at, deleted_at 
    `

	finalQuery := selectColumns + baseQuery + orderClause + limitClause

	rows, err := r.db.Query(finalQuery, dataArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	// --- 6. SCANNING LOOP ---
	for rows.Next() {
		var user models.User
		// Scan satu per satu (Copy Paste dari FindAll sebelumnya)
		err := rows.Scan(
			&user.ID, &user.IDMember, &user.GoogleUID, &user.Name, &user.Email,
			&user.NPWP, &user.NIK, &user.PlaceOfBirth, &user.Birth, &user.Gender,
			&user.Address, &user.PosCode, &user.Religion, &user.MaritalStatus, &user.Job,
			&user.Citizenship, &user.ActivePeriod, &user.BloodType, &user.PhoneNumber,
			&user.IsVerified, &user.RejectedReason, &user.RegisterLocation, &user.RegisterIP,
			&user.KTPPicture, &user.ProfilePicture, &user.GooglePicture,
			&user.LastEducation, &user.ActiveAs, &user.MotherName,
			&user.CreatedAt, &user.UpdatedAt, &user.DeletedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		users = append(users, user)
	}

	return users, total, nil
}

func (r *userRepository) GetUnverifiedUsers() ([]models.User, error) {
	// 1. Tulis Query SELECT (Lengkap Semua Kolom)
	// Filter: is_verified = 'pending' DAN belum dihapus (deleted_at IS NULL)
	// Urutan: created_at ASC (Siapa cepat dia dapat)
	query := `
        SELECT 
            id, id_member, google_uid, name, email, 
            npwp, nik, place_of_birth, birth, gender, 
            address, pos_code, religion, marital_status, job, 
            citizenship, active_period, blood_type, phone_number, 
            is_verified, rejected_reason, register_location, register_ip, 
            ktp_picture, profile_picture, google_picture, 
            last_education, active_as, mother_name, 
            created_at, updated_at, deleted_at
        FROM users
        WHERE is_verified = ? AND deleted_at IS NULL
        ORDER BY created_at ASC
    `

	// 2. Eksekusi Query
	// Parameter pertama adalah string "pending"
	rows, err := r.db.Query(query, "pending")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User

	// 3. Iterasi & Scanning
	for rows.Next() {
		var user models.User

		// Urutan Scan WAJIB sama dengan urutan SELECT di atas
		err := rows.Scan(
			&user.ID, &user.IDMember, &user.GoogleUID, &user.Name, &user.Email,
			&user.NPWP, &user.NIK, &user.PlaceOfBirth, &user.Birth, &user.Gender,
			&user.Address, &user.PosCode, &user.Religion, &user.MaritalStatus, &user.Job,
			&user.Citizenship, &user.ActivePeriod, &user.BloodType, &user.PhoneNumber,
			&user.IsVerified, &user.RejectedReason, &user.RegisterLocation, &user.RegisterIP,
			&user.KTPPicture, &user.ProfilePicture, &user.GooglePicture,
			&user.LastEducation, &user.ActiveAs, &user.MotherName,
			&user.CreatedAt, &user.UpdatedAt, &user.DeletedAt,
		)

		if err != nil {
			return nil, err
		}

		users = append(users, user)
	}

	// Cek error iterasi
	if err = rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}

// 2. Update status jadi 1
func (r *userRepository) VerifyUser(userID int) error {
	// 1. Tulis Query UPDATE
	// Kita update status JADI 'verified' DAN update jam 'updated_at'
	query := "UPDATE users SET is_verified = ?, updated_at = ? WHERE id = ?"

	// 2. Eksekusi
	// ? ke-1: "verified"
	// ? ke-2: time.Now()
	// ? ke-3: userID
	result, err := r.db.Exec(query, "verified", time.Now(), userID)

	if err != nil {
		return err // Error SQL
	}

	// 3. Validasi (Opsional)
	// Pastikan ada user yang ter-update. Kalau 0 berarti ID salah/tidak ketemu.
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("user dengan id %d tidak ditemukan", userID)
	}

	return nil
}

func (r *userRepository) GetDashboardStats() (models.DashboardStats, error) {
	var stats models.DashboardStats

	// === A. PERSIAPAN WAKTU (Sama persis dengan logika Go sebelumnya) ===
	now := time.Now()

	// 1. Start of Day
	startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	// 2. Start of Month
	startOfMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())

	// 3. Start of Week
	weekday := int(now.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	startOfWeek := startOfDay.AddDate(0, 0, -(weekday - 1))

	// === B. QUERY SINGLE SHOT (Optimized) ===
	// Kita menghitung semuanya sekaligus dalam satu tarikan napas database.
	// Teknik: SUM(CASE WHEN kondisi THEN 1 ELSE 0 END)
	query := `
        SELECT
            -- 1. Total User
            COUNT(*) as total_users,
            
            -- 2. Status Stats
            COALESCE(SUM(CASE WHEN is_verified = 'verified' THEN 1 ELSE 0 END), 0),
            COALESCE(SUM(CASE WHEN is_verified = 'pending' THEN 1 ELSE 0 END), 0),
            COALESCE(SUM(CASE WHEN is_verified = 'rejected' THEN 1 ELSE 0 END), 0),
            
            -- 3. Gender Stats (Sesuaikan string 'Laki-laki' dengan isi DB Anda)
            COALESCE(SUM(CASE WHEN gender = 'Laki-laki' THEN 1 ELSE 0 END), 0),
            COALESCE(SUM(CASE WHEN gender = 'Perempuan' THEN 1 ELSE 0 END), 0),
            
            -- 4. Time Period Stats
            COALESCE(SUM(CASE WHEN created_at >= ? THEN 1 ELSE 0 END), 0), -- Hari Ini
            COALESCE(SUM(CASE WHEN created_at >= ? THEN 1 ELSE 0 END), 0), -- Minggu Ini
            COALESCE(SUM(CASE WHEN created_at >= ? THEN 1 ELSE 0 END), 0)  -- Bulan Ini

        FROM users
        WHERE deleted_at IS NULL
    `

	// === C. EKSEKUSI & SCAN ===
	// Urutan parameter ? harus sesuai: Hari Ini, Minggu Ini, Bulan Ini
	err := r.db.QueryRow(query, startOfDay, startOfWeek, startOfMonth).Scan(
		&stats.TotalUsers,

		&stats.TotalVerified,
		&stats.TotalPending,
		&stats.TotalRejected,

		&stats.GenderMale,
		&stats.GenderFemale,

		&stats.NewUsersToday,
		&stats.NewUsersThisWeek,
		&stats.NewUsersThisMonth,
	)

	if err != nil {
		return stats, err
	}

	return stats, nil
}

func (r *userRepository) UpdateVerification(userID int, status string, reason string) error {
	// 1. Tulis Query UPDATE
	// Kita update 3 kolom: is_verified, rejected_reason, dan updated_at
	query := `
        UPDATE users 
        SET is_verified = ?, rejected_reason = ?, updated_at = ? 
        WHERE id = ?
    `

	// 2. Eksekusi Query
	// Perhatikan urutan parameter tanda tanya (?)
	// 1. status
	// 2. reason
	// 3. time.Now() (Manual update timestamp)
	// 4. userID (WHERE clause)
	result, err := r.db.Exec(query, status, reason, time.Now(), userID)

	if err != nil {
		return err
	}

	// 3. Validasi (Opsional)
	// Cek apakah ada user yang terupdate. Jika 0, berarti ID user tidak ditemukan.
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("gagal update: user dengan id %d tidak ditemukan", userID)
	}

	return nil
}

func (r *userRepository) UpdateUser(userID int, req models.UpdateProfileRequest) error {
	// 1. Tulis Query UPDATE
	// Kita update 5 kolom: name, nik, phone_number, address, dan updated_at
	query := `
        UPDATE users 
        SET 
            name = ?, 
            nik = ?, 
            phone_number = ?, 
            address = ?, 
            updated_at = ?
        WHERE id = ?
    `

	// 2. Persiapan Data Nullable (PENTING) ⚠️
	// Karena NIK, Phone, dan Address di database bersifat UNIQUE dan NULLABLE,
	// Kita harus pastikan kalau string-nya kosong (""), kita kirim NIL ke database.
	// Kalau kita kirim string kosong "", nanti database error "Duplicate entry" saat user kedua update profil.

	var nik interface{} = req.NIK
	if req.NIK == "" {
		nik = nil
	}

	var phone interface{} = req.Phone
	if req.Phone == "" {
		phone = nil
	}

	var address interface{} = req.Address
	if req.Address == "" {
		address = nil
	}

	// 3. Eksekusi Query
	// Urutan parameter tanda tanya (?)
	// 1. name
	// 2. nik
	// 3. phone
	// 4. address
	// 5. updated_at (time.Now)
	// 6. userID (WHERE clause)

	result, err := r.db.Exec(query,
		req.FullName,
		nik,
		phone,
		address,
		time.Now(),
		userID,
	)

	if err != nil {
		return err
	}

	// 4. Validasi
	// Cek apakah ada baris yang berubah
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("user dengan id %d tidak ditemukan, gagal update", userID)
	}

	return nil
}

func (r *userRepository) FindUserByID(id int) (*models.User, error) {
	var user models.User

	// 1. Tulis Query SELECT (Sebutkan semua kolom agar aman)
	// Filter: ID cocok DAN belum dihapus (deleted_at IS NULL)
	query := `
        SELECT 
            id, id_member, google_uid, name, email, 
            npwp, nik, place_of_birth, birth, gender, 
            address, pos_code, religion, marital_status, job, 
            citizenship, active_period, blood_type, phone_number, 
            is_verified, rejected_reason, register_location, register_ip, 
            ktp_picture, profile_picture, google_picture, 
            last_education, active_as, mother_name, 
            created_at, updated_at, deleted_at
        FROM users
        WHERE id = ? AND deleted_at IS NULL
        LIMIT 1
    `

	// 2. Eksekusi QueryRow & Scan
	// Gunakan QueryRow karena kita hanya mengharapkan 1 hasil
	// URUTAN SCAN HARUS SAMA DENGAN SELECT DI ATAS
	err := r.db.QueryRow(query, id).Scan(
		&user.ID,
		&user.IDMember,  // Pointer
		&user.GoogleUID, // Pointer
		&user.Name,
		&user.Email,
		&user.NPWP,         // Pointer
		&user.NIK,          // Pointer
		&user.PlaceOfBirth, // Pointer
		&user.Birth,        // Pointer
		&user.Gender,
		&user.Address, // Pointer
		&user.PosCode,
		&user.Religion,
		&user.MaritalStatus,
		&user.Job,
		&user.Citizenship,
		&user.ActivePeriod,
		&user.BloodType,
		&user.PhoneNumber, // Pointer
		&user.IsVerified,
		&user.RejectedReason,
		&user.RegisterLocation,
		&user.RegisterIP,
		&user.KTPPicture, // Pointer
		&user.ProfilePicture,
		&user.GooglePicture,
		&user.LastEducation,
		&user.ActiveAs,
		&user.MotherName,
		&user.CreatedAt,
		&user.UpdatedAt,
		&user.DeletedAt, // Support Scan gorm.DeletedAt
	)

	// 3. Handle Error
	if err != nil {
		if err == sql.ErrNoRows {
			// Kita kembalikan nil, dan error spesifik agar mudah dicek di Service/Handler
			return nil, fmt.Errorf("user dengan id %d tidak ditemukan", id)
		}
		return nil, err
	}

	return &user, nil
}
