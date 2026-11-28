package model

import "time"

const (
	PeranAdmin  = "admin"
	PeranMember = "member"

	StatusDipinjam     = "dipinjam"
	StatusDikembalikan = "dikembalikan"
)

type User struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Nama      string    `gorm:"size:100;not null" json:"nama"`
	Email     string    `gorm:"size:150;uniqueIndex;not null" json:"email"`
	Password  string    `gorm:"size:255;not null" json:"-"` // tidak pernah muncul di respons
	Peran     string    `gorm:"size:20;not null;default:member" json:"peran"`
	CreatedAt time.Time `json:"created_at"`
}

type Kategori struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Nama      string    `gorm:"size:100;uniqueIndex;not null" json:"nama"`
	Deskripsi string    `gorm:"size:255" json:"deskripsi"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Buku struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	Judul      string    `gorm:"size:200;not null" json:"judul"`
	Penulis    string    `gorm:"size:150;not null" json:"penulis"`
	Tahun      int       `json:"tahun"`
	Stok       int       `gorm:"not null;default:0" json:"stok"`
	KategoriID uint      `gorm:"not null;index" json:"kategori_id"`
	Kategori   *Kategori `gorm:"foreignKey:KategoriID" json:"kategori,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type Peminjaman struct {
	ID             uint       `gorm:"primaryKey" json:"id"`
	UserID         uint       `gorm:"not null;index" json:"user_id"`
	User           *User      `gorm:"foreignKey:UserID" json:"user,omitempty"`
	BukuID         uint       `gorm:"not null;index" json:"buku_id"`
	Buku           *Buku      `gorm:"foreignKey:BukuID" json:"buku,omitempty"`
	TanggalPinjam  time.Time  `json:"tanggal_pinjam"`
	JatuhTempo     time.Time  `json:"jatuh_tempo"`
	TanggalKembali *time.Time `json:"tanggal_kembali"`
	Status         string     `gorm:"size:20;not null;default:dipinjam;index" json:"status"`
	Catatan        string     `gorm:"size:255" json:"catatan"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

func (Peminjaman) TableName() string { return "peminjaman" }
