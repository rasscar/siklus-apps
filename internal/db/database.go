// Package db mengimplementasikan layer persistence menggunakan SQLite.
// Semua data disimpan lokal di perangkat sesuai prinsip privasi SIKLUS.
package db

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	_ "github.com/mattn/go-sqlite3"

	"github.com/siklus/app/internal/model"
)

// Database adalah wrapper utama untuk koneksi SQLite
type Database struct {
	conn *sql.DB
}

// Open membuka (atau membuat) database SQLite di path yang diberikan
func Open(path string) (*Database, error) {
	conn, err := sql.Open("sqlite3", path+"?_journal_mode=WAL&_foreign_keys=on")
	if err != nil {
		return nil, fmt.Errorf("db.Open: %w", err)
	}
	conn.SetMaxOpenConns(1) // SQLite: single writer
	db := &Database{conn: conn}
	if err := db.migrate(); err != nil {
		return nil, fmt.Errorf("db.migrate: %w", err)
	}
	return db, nil
}

// Close menutup koneksi database
func (db *Database) Close() error {
	return db.conn.Close()
}

// migrate menjalankan schema migration awal
func (db *Database) migrate() error {
	schema := `
	CREATE TABLE IF NOT EXISTS users (
		id          INTEGER PRIMARY KEY AUTOINCREMENT,
		nama        TEXT NOT NULL,
		nomor_hp    TEXT NOT NULL UNIQUE,
		role        TEXT NOT NULL DEFAULT 'siklus',
		pin_hash    TEXT,
		created_at  DATETIME NOT NULL DEFAULT (datetime('now')),
		updated_at  DATETIME NOT NULL DEFAULT (datetime('now'))
	);

	CREATE TABLE IF NOT EXISTS cycle_records (
		id               INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id          INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		tanggal_mulai    DATE NOT NULL,
		tanggal_selesai  DATE,
		durasi_haid      INTEGER DEFAULT 0,
		durasi_siklus    INTEGER DEFAULT 0,
		keluhan          TEXT DEFAULT '[]',
		catatan_harian   TEXT DEFAULT '',
		created_at       DATETIME NOT NULL DEFAULT (datetime('now'))
	);

	CREATE TABLE IF NOT EXISTS harian_logs (
		id             INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id        INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		tanggal        DATE NOT NULL,
		keluhan        TEXT DEFAULT '[]',
		mood           INTEGER DEFAULT 3,
		mood_label     TEXT DEFAULT '',
		berat_badan    REAL DEFAULT 0,
		tinggi_badan   REAL DEFAULT 0,
		bmi            REAL DEFAULT 0,
		langkah        INTEGER DEFAULT 0,
		detak_jantung  INTEGER DEFAULT 0,
		created_at     DATETIME NOT NULL DEFAULT (datetime('now')),
		UNIQUE(user_id, tanggal)
	);

	CREATE TABLE IF NOT EXISTS gayahidup_logs (
		id                  INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id             INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		tanggal             DATE NOT NULL,
		porsi_makan         TEXT DEFAULT 'sedang',
		kategori_rasa       TEXT DEFAULT '[]',
		jam_mulai_tidur     DATETIME,
		jam_bangun_tidur    DATETIME,
		durasi_tidur_menit  INTEGER DEFAULT 0,
		kualitas_tidur      INTEGER DEFAULT 3,
		catatan_tidur       TEXT DEFAULT '',
		created_at          DATETIME NOT NULL DEFAULT (datetime('now')),
		UNIQUE(user_id, tanggal)
	);

	CREATE TABLE IF NOT EXISTS suplemen_logs (
		id          INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id     INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		tanggal     DATE NOT NULL,
		nama        TEXT NOT NULL,
		waktu_dosis TEXT DEFAULT '',
		diminum     INTEGER DEFAULT 0,
		created_at  DATETIME NOT NULL DEFAULT (datetime('now'))
	);

	CREATE TABLE IF NOT EXISTS medical_notes (
		id                   INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id              INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		tanggal_konsultasi   DATE NOT NULL,
		nama_dokter          TEXT DEFAULT '',
		spesialisasi         TEXT DEFAULT '',
		anjuran              TEXT DEFAULT '',
		diagnosis            TEXT DEFAULT '',
		tindak_lanjut        TEXT DEFAULT '',
		created_at           DATETIME NOT NULL DEFAULT (datetime('now'))
	);

	CREATE TABLE IF NOT EXISTS laporan_ekspor (
		id            INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id       INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		periode       TEXT NOT NULL,
		tanggal_buat  DATETIME NOT NULL DEFAULT (datetime('now')),
		path_file     TEXT DEFAULT '',
		kode_dekripsi TEXT DEFAULT '',
		terenkripsi   INTEGER DEFAULT 1
	);

	CREATE INDEX IF NOT EXISTS idx_cycle_user ON cycle_records(user_id, tanggal_mulai);
	CREATE INDEX IF NOT EXISTS idx_harian_user ON harian_logs(user_id, tanggal);
	CREATE INDEX IF NOT EXISTS idx_gayahidup_user ON gayahidup_logs(user_id, tanggal);
	`
	_, err := db.conn.Exec(schema)
	return err
}

// ===== USER OPERATIONS =====

// InsertUser menyimpan pengguna baru
func (db *Database) InsertUser(u *model.User) (int64, error) {
	res, err := db.conn.Exec(
		`INSERT INTO users (nama, nomor_hp, role, pin_hash) VALUES (?, ?, ?, ?)`,
		u.Nama, u.NomorHP, string(u.Role), u.PINHash,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// GetUserByHP mengambil pengguna berdasarkan nomor HP
func (db *Database) GetUserByHP(nomorHP string) (*model.User, error) {
	row := db.conn.QueryRow(
		`SELECT id, nama, nomor_hp, role, pin_hash, created_at, updated_at FROM users WHERE nomor_hp = ?`,
		nomorHP,
	)
	u := &model.User{}
	var roleStr string
	err := row.Scan(&u.ID, &u.Nama, &u.NomorHP, &roleStr, &u.PINHash, &u.CreatedAt, &u.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	u.Role = model.AppRole(roleStr)
	return u, nil
}

// UpdateUserRole memperbarui role pengguna
func (db *Database) UpdateUserRole(userID int64, role model.AppRole) error {
	_, err := db.conn.Exec(`UPDATE users SET role = ?, updated_at = datetime('now') WHERE id = ?`, string(role), userID)
	return err
}

// ===== CYCLE RECORD OPERATIONS =====

// InsertCycleRecord menyimpan catatan siklus baru
func (db *Database) InsertCycleRecord(r *model.CycleRecord) (int64, error) {
	keluhan, _ := json.Marshal(r.Keluhan)
	var tanggalSelesai interface{}
	if r.TanggalSelesai != nil {
		tanggalSelesai = r.TanggalSelesai.Format("2006-01-02")
	}
	res, err := db.conn.Exec(
		`INSERT INTO cycle_records (user_id, tanggal_mulai, tanggal_selesai, durasi_haid, durasi_siklus, keluhan, catatan_harian)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		r.UserID, r.TanggalMulai.Format("2006-01-02"), tanggalSelesai,
		r.DurasiHaid, r.DurasiSiklus, string(keluhan), r.CatatanHarian,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// GetCycleRecords mengambil semua catatan siklus pengguna (urut dari terlama)
func (db *Database) GetCycleRecords(userID int64) ([]model.CycleRecord, error) {
	rows, err := db.conn.Query(
		`SELECT id, user_id, tanggal_mulai, tanggal_selesai, durasi_haid, durasi_siklus, keluhan, catatan_harian, created_at
		 FROM cycle_records WHERE user_id = ? ORDER BY tanggal_mulai ASC`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []model.CycleRecord
	for rows.Next() {
		var r model.CycleRecord
		var keluhanJSON string
		var tanggalSelesaiStr sql.NullString
		var tanggalMulaiStr string
		err := rows.Scan(&r.ID, &r.UserID, &tanggalMulaiStr, &tanggalSelesaiStr,
			&r.DurasiHaid, &r.DurasiSiklus, &keluhanJSON, &r.CatatanHarian, &r.CreatedAt)
		if err != nil {
			return nil, err
		}
		r.TanggalMulai, _ = time.Parse("2006-01-02", tanggalMulaiStr)
		if tanggalSelesaiStr.Valid {
			t, _ := time.Parse("2006-01-02", tanggalSelesaiStr.String)
			r.TanggalSelesai = &t
		}
		json.Unmarshal([]byte(keluhanJSON), &r.Keluhan)
		records = append(records, r)
	}
	return records, rows.Err()
}

// UpdateCycleKeluhan memperbarui keluhan pada catatan siklus tertentu
func (db *Database) UpdateCycleKeluhan(cycleID int64, keluhan []string) error {
	j, _ := json.Marshal(keluhan)
	_, err := db.conn.Exec(`UPDATE cycle_records SET keluhan = ? WHERE id = ?`, string(j), cycleID)
	return err
}

// ===== HARIAN LOG OPERATIONS =====

// UpsertHarianLog menyimpan atau memperbarui log harian
func (db *Database) UpsertHarianLog(l *model.HarianLog) error {
	keluhan, _ := json.Marshal(l.Keluhan)
	_, err := db.conn.Exec(
		`INSERT INTO harian_logs (user_id, tanggal, keluhan, mood, mood_label, berat_badan, tinggi_badan, bmi, langkah, detak_jantung)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT(user_id, tanggal) DO UPDATE SET
		   keluhan=excluded.keluhan, mood=excluded.mood, mood_label=excluded.mood_label,
		   berat_badan=excluded.berat_badan, bmi=excluded.bmi,
		   langkah=excluded.langkah, detak_jantung=excluded.detak_jantung`,
		l.UserID, l.Tanggal.Format("2006-01-02"), string(keluhan),
		l.Mood, l.MoodLabel, l.BeratBadan, l.TinggiBadan, l.BMI, l.Langkah, l.DetakJantung,
	)
	return err
}

// GetHarianLogs mengambil log harian dalam rentang waktu
func (db *Database) GetHarianLogs(userID int64, dari, sampai time.Time) ([]model.HarianLog, error) {
	rows, err := db.conn.Query(
		`SELECT id, user_id, tanggal, keluhan, mood, mood_label, berat_badan, tinggi_badan, bmi, langkah, detak_jantung, created_at
		 FROM harian_logs WHERE user_id = ? AND tanggal BETWEEN ? AND ? ORDER BY tanggal ASC`,
		userID, dari.Format("2006-01-02"), sampai.Format("2006-01-02"),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []model.HarianLog
	for rows.Next() {
		var l model.HarianLog
		var keluhanJSON, tanggalStr string
		err := rows.Scan(&l.ID, &l.UserID, &tanggalStr, &keluhanJSON, &l.Mood, &l.MoodLabel,
			&l.BeratBadan, &l.TinggiBadan, &l.BMI, &l.Langkah, &l.DetakJantung, &l.CreatedAt)
		if err != nil {
			return nil, err
		}
		l.Tanggal, _ = time.Parse("2006-01-02", tanggalStr)
		json.Unmarshal([]byte(keluhanJSON), &l.Keluhan)
		logs = append(logs, l)
	}
	return logs, rows.Err()
}

// ===== GAYA HIDUP OPERATIONS =====

// UpsertGayaHidupLog menyimpan atau memperbarui log gaya hidup
func (db *Database) UpsertGayaHidupLog(l *model.GayaHidupLog) error {
	kategoriJSON, _ := json.Marshal(l.KategoriRasa)
	var jamMulai, jamBangun interface{}
	if l.JamMulaiTidur != nil {
		jamMulai = l.JamMulaiTidur.Format(time.RFC3339)
	}
	if l.JamBangunTidur != nil {
		jamBangun = l.JamBangunTidur.Format(time.RFC3339)
	}
	_, err := db.conn.Exec(
		`INSERT INTO gayahidup_logs (user_id, tanggal, porsi_makan, kategori_rasa, jam_mulai_tidur, jam_bangun_tidur, durasi_tidur_menit, kualitas_tidur, catatan_tidur)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT(user_id, tanggal) DO UPDATE SET
		   porsi_makan=excluded.porsi_makan, kategori_rasa=excluded.kategori_rasa,
		   jam_mulai_tidur=excluded.jam_mulai_tidur, jam_bangun_tidur=excluded.jam_bangun_tidur,
		   durasi_tidur_menit=excluded.durasi_tidur_menit, kualitas_tidur=excluded.kualitas_tidur`,
		l.UserID, l.Tanggal.Format("2006-01-02"), l.PorsiMakan, string(kategoriJSON),
		jamMulai, jamBangun, l.DurasiTidurMenit, l.KualitasTidur, l.CatatanTidur,
	)
	return err
}
