package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"koperasi_gerai/internal/models"
	"time"
)

type AdminRepository interface {
	FindByGoogleUID(uid string) (*models.Admin, error)
	CreateTestAdmin(admin *models.Admin) (*models.Admin, error)
	UpdateRefreshToken(adminID int, refreshToken string) error
	FindByRefreshToken(refreshToken string) (*models.Admin, error)
	FindByID(id int) (*models.Admin, error)
	CreateLoginLog(log *models.AdminLogLogin) error
	FindByEmail(email string) (*models.Admin, error)
	CreateUser(user models.User) (*models.User, error)
	SaveRefreshToken(userID int64, token string, expiration time.Time, userEmail string) error
	UpdateFCMToken(adminID int64, token string) error
	GetTokensByRole(role string) ([]string, error)
}

type adminRepository struct {
	db *sql.DB
}

func NewAdminRepository(db *sql.DB) AdminRepository {
	return &adminRepository{db}
}

func (r *adminRepository) FindByID(id int) (*models.Admin, error) {
	var admin models.Admin

	// 1. Tulis Query SQL
	// Sebaiknya tulis nama kolom satu per satu (jangan SELECT *)
	// agar urutannya pasti dan tidak error saat Scan.
	query := `
        SELECT id, email, name, user_id, google_uid, role, created_at, updated_at, is_active, refresh_token 
        FROM admins 
        WHERE id = ?
    `

	// 2. Eksekusi Query & Scan Hasilnya
	// Urutan variabel di dalam Scan() WAJIB SAMA PERSIS dengan urutan SELECT di atas.
	err := r.db.QueryRow(query, id).Scan(
		&admin.ID,
		&admin.Email,
		&admin.Name,
		&admin.UserID, // Pastikan struct field ini *string atau sql.NullString jika di DB boleh NULL
		&admin.GoogleUID,
		&admin.Role, // Pastikan struct field ini *time.Time atau sql.NullTime
		&admin.CreatedAt,
		&admin.UpdatedAt,
		&admin.IsActive,
		&admin.RefreshToken,
	)

	// 3. Handle Error
	if err != nil {
		// Jika data tidak ditemukan, errornya spesifik: sql.ErrNoRows
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("admin dengan id %d tidak ditemukan", id)
		}
		// Error lain (koneksi db, syntax error, dll)
		return nil, err
	}

	return &admin, nil
}

func (r *adminRepository) UpdateRefreshToken(adminID int, refreshToken string) error {
	// 1. Tulis Query SQL
	// Gunakan ? sebagai placeholder agar aman dari SQL Injection
	query := "UPDATE admins SET refresh_token = ? WHERE id = ?"

	// 2. Eksekusi Query
	// Perhatikan urutan parameter harus sesuai dengan urutan tanda tanya (?) di query.
	// ? ke-1: refreshToken
	// ? ke-2: adminID
	_, err := r.db.Exec(query, refreshToken, adminID)

	return err
}

// Implementasi Cari by Refresh Token
func (r *adminRepository) FindByRefreshToken(refreshToken string) (*models.Admin, error) {
	var admin models.Admin

	// 1. Query SQL
	// Kita cari berdasarkan kolom refresh_token
	query := `
        SELECT id, email, name, user_id, google_uid, role, created_at, updated_at, is_active, refresh_token 
        FROM admins 
        WHERE refresh_token = ? 
        LIMIT 1
    `

	// 2. Eksekusi & Scan
	// Ingat: Urutan Scan WAJIB sama dengan urutan SELECT
	err := r.db.QueryRow(query, refreshToken).Scan(
		&admin.ID,
		&admin.Email,
		&admin.Name,
		&admin.UserID, // Pastikan struct field ini *string atau sql.NullString jika di DB boleh NULL
		&admin.GoogleUID,
		&admin.Role, // Pastikan struct field ini *time.Time atau sql.NullTime
		&admin.CreatedAt,
		&admin.UpdatedAt,
		&admin.IsActive,
		&admin.RefreshToken,
	)

	// 3. Handle Error
	if err != nil {
		if err == sql.ErrNoRows {
			// Error khusus jika token tidak ada di DB
			return nil, errors.New("refresh token invalid atau tidak ditemukan")
		}
		return nil, err
	}

	return &admin, nil
}

func (r *adminRepository) FindByGoogleUID(uid string) (*models.Admin, error) {
	var admin models.Admin

	// Inisialisasi struct User di dalamnya (Penting!)
	admin.User = models.User{}

	// 1. QUERY DENGAN JOIN
	// Kita mencari Admin, tapi filter-nya pakai 'google_uid' milik tabel Users
	query := `
        SELECT 
            a.id, a.user_id, a.name, a.role, a.refresh_token,
            u.email, u.google_uid
        FROM admins a
        INNER JOIN users u ON a.user_id = u.id
        WHERE u.google_uid = ?
        LIMIT 1
    `

	// 2. SCANNING
	// Urutan harus sama persis dengan SELECT di atas
	err := r.db.QueryRow(query, uid).Scan(
		&admin.ID,
		&admin.UserID,
		&admin.Name,
		&admin.Role,
		&admin.RefreshToken, // Pastikan ini pointer *string di struct

		// Data User
		&admin.User.Email,
		&admin.User.GoogleUID, // Pastikan ini pointer *string
	)

	// 3. ERROR HANDLING
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("admin dengan google account ini tidak ditemukan")
		}
		return nil, err
	}

	return &admin, nil
}

// 2. Menyimpan Admin Baru + User Baru (TRANSACTION)

func (r *adminRepository) CreateTestAdmin(admin *models.Admin) (*models.Admin, error) {
	tx, _ := r.db.Begin()

	// 1. Insert ke tabel USERS
	res, err := tx.Exec("INSERT INTO users (name, email, google_uid, is_verified, updated_at) VALUES (?, ?, ?, ?, ?)",
		admin.User.Name, admin.User.Email, admin.User.GoogleUID, "pending", time.Now())
	if err != nil {
		tx.Rollback()
		return nil, err
	}
	userID, _ := res.LastInsertId()
	admin.UserID = int64(userID) // Simpan ID baru

	// 2. Insert ke tabel ADMINS
	_, err = tx.Exec("INSERT INTO admins (user_id, role, name, google_uid, email) VALUES (?, ?, ?, ?, ?)", userID, admin.Role, admin.User.Name, admin.User.GoogleUID, admin.User.Email)
	if err != nil {
		tx.Rollback()
		return nil, err
	}

	tx.Commit()
	return admin, nil
}

func (r *adminRepository) CreateLoginLog(log *models.AdminLogLogin) error {
	// 1. Handle Timestamp Manual
	// Karena tidak ada GORM 'autoCreateTime', kita isi waktu sekarang
	log.CreatedAt = time.Now()

	// 2. Query Insert
	// Pastikan nama tabel di database Anda sesuai (biasanya admin_log_logins)
	query := `
        INSERT INTO admin_log_logins (admin_id, ip_address, user_agent, created_at)
        VALUES (?, ?, ?, ?)
    `

	// 3. Eksekusi
	res, err := r.db.Exec(query,
		log.AdminID,
		log.IPAddress,
		log.UserAgent,
		log.CreatedAt,
	)

	if err != nil {
		return err
	}

	// 4. Update ID di Struct (Agar mirip behavior GORM)
	// Ambil ID yang baru saja digenerate database
	id, err := res.LastInsertId()
	if err == nil {
		log.ID = id
	}

	return nil
}

func (r *adminRepository) FindByEmail(email string) (*models.Admin, error) {
	var admin models.Admin

	// 1. Inisialisasi struct User (Penting agar tidak error nil pointer)
	admin.User = models.User{}

	// 2. Query SQL dengan JOIN
	// Kita ambil data Admin, lalu filter berdasarkan Email milik tabel Users
	query := `
        SELECT 
            a.id, a.user_id, a.name, a.role, a.refresh_token,
            u.email, u.google_uid
        FROM admins a
        INNER JOIN users u ON a.user_id = u.id
        WHERE u.email = ?
        LIMIT 1
    `

	// 3. Eksekusi & Scan
	// Urutan Scan harus sama persis dengan urutan SELECT di atas
	err := r.db.QueryRow(query, email).Scan(
		&admin.ID,
		&admin.UserID,
		&admin.Name,
		&admin.Role,
		&admin.RefreshToken, // Pointer (*string)

		// Data User
		&admin.User.Email,
		&admin.User.GoogleUID, // Pointer (*string)
	)

	// 4. Handle Error
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("admin dengan email ini tidak ditemukan")
		}
		return nil, err
	}

	return &admin, nil
}

func (r *adminRepository) CreateUser(user models.User) (*models.User, error) {
	// 1. Handle Timestamp Manual
	// GORM biasanya otomatis isi ini, sekarang kita isi sendiri
	now := time.Now()
	user.CreatedAt = now
	user.UpdatedAt = now

	// Set default value jika kosong (opsional, tergantung logic app Anda)
	if user.IsVerified == "" {
		user.IsVerified = "pending" // Default verified status
	}

	// 2. Query Insert
	// Sesuaikan kolom dengan struktur tabel database Anda
	query := `
        INSERT INTO users (name, email, google_uid, is_verified, created_at, updated_at)
        VALUES (?, ?, ?, ?, ?, ?)
    `

	// 3. Eksekusi
	// Driver database/sql pintar menangani Pointer.
	// Jika user.GoogleUID isinya nil, dia otomatis kirim NULL ke database.
	res, err := r.db.Exec(query,
		user.Name,
		user.Email,
		user.GoogleUID, // Pointer (*string) aman disini
		user.IsVerified,
		user.CreatedAt,
		user.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	// 4. Ambil ID Baru (Auto Increment)
	// Agar struct yang direturn punya ID yang valid
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}

	user.ID = int64(id) // Update ID di struct

	return &user, nil
}

func (r *adminRepository) SaveRefreshToken(userID int64, token string, expiration time.Time, userEmail string) error {
	// 1. Tulis Query Update
	// Kita update 'refresh_token' dan 'token_expires_at' berdasarkan 'user_id'
	query := `
        UPDATE admins 
        SET refresh_token = ?, token_expires_at = ? 
        WHERE user_id = ?
    `

	// 2. Eksekusi
	// Urutan parameter harus sesuai tanda tanya (?)
	// ? ke-1: token
	// ? ke-2: expiration
	// ? ke-3: userID
	result, err := r.db.Exec(query, token, expiration, userID)

	if err != nil {
		return err // Error SQL (syntax/koneksi)
	}

	// 3. Validasi (Opsional tapi Recommended)
	// Cek apakah ada baris yang berubah. Jika 0, berarti User ID tidak ditemukan di tabel admins.
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("admin dengan user id %d tidak ditemukan, gagal simpan token", userID)
	}

	return nil
}

func (r *adminRepository) UpdateFCMToken(adminID int64, token string) error {
	fmt.Println("token : ", token)
	query := `UPDATE admins SET fcm_token = ? WHERE user_id = ?`
	res, err := r.db.Exec(query, token, adminID)
	if err != nil {
		fmt.Println("❌ SQL Error:", err) // Print error SQL
		return err
	}

	// Cek berapa baris yang berubah
	count, _ := res.RowsAffected()
	fmt.Printf("✅ SQL Success. Baris yang diupdate: %d (ID: %d)\n", count, adminID)

	return nil
}

func (r *adminRepository) GetTokensByRole(role string) ([]string, error) {
	// Kita filter yang tokennya TIDAK NULL dan TIDAK KOSONG
	query := `SELECT fcm_token FROM admins WHERE role = ? AND fcm_token IS NOT NULL AND fcm_token != ''`

	rows, err := r.db.Query(query, role)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tokens []string
	for rows.Next() {
		var token string
		if err := rows.Scan(&token); err != nil {
			continue // Skip jika ada data error
		}
		tokens = append(tokens, token)
	}
	return tokens, nil
}
