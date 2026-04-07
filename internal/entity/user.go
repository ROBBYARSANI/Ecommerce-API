package entity

import "time"

type User struct {
	ID           uint          `gorm:"primaryKey" json:"id"`
	Nama         string        `gorm:"type:varchar(100);not null" json:"nama"`
	Email        string        `gorm:"type:varchar(100);uniqueIndex;not null" json:"email"`
	NoTelp       string        `gorm:"type:varchar(20);index" json:"no_telp"`
	KataSandi    string        `gorm:"type:varchar(255);not null" json:"-"`
	Role         string        `gorm:"type:enum('admin','user');default:'user'" json:"role"`
	TanggalLahir string        `gorm:"type:varchar(10)" json:"tanggal_lahir"`
	Pekerjaan    string        `gorm:"type:varchar(100)" json:"pekerjaan"`
	IdProvinsi   string        `gorm:"type:varchar(10)" json:"id_provinsi"`
	IdKota       string        `gorm:"type:varchar(10)" json:"id_kota"`
	CreatedAt    time.Time     `json:"created_at"`
	UpdatedAt    time.Time     `json:"updated_at"`
	Toko         *Store        `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;foreignKey:UserID;-:all" json:"toko,omitempty"`
	Alamat       []Address     `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;foreignKey:UserID;-:all" json:"alamat,omitempty"`
	Transaksi    []Transaction `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;foreignKey:UserID;-:all" json:"transaksi,omitempty"`
}

type Store struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"uniqueIndex;not null" json:"user_id"`
	NamaToko  string    `gorm:"type:varchar(150);not null" json:"nama_toko"`
	UrlFoto   string    `gorm:"type:text" json:"url_foto"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	User      *User     `gorm:"foreignKey:UserID" json:"-"`
	Products  []Product `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;foreignKey:TokoID" json:"products,omitempty"`
}
