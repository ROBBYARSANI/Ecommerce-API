package entity

import "time"

type Address struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	UserID       uint      `gorm:"not null;index" json:"user_id"`
	JudulAlamat  string    `gorm:"type:varchar(100);not null" json:"judul_alamat"`
	NamaPenerima string    `gorm:"type:varchar(150);not null" json:"nama_penerima"`
	NoTelp       string    `gorm:"type:varchar(20);not null" json:"no_telp"`
	DetailAlamat string    `gorm:"type:text;not null" json:"detail_alamat"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	User         *User     `gorm:"foreignKey:UserID" json:"-"`
}

type Category struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	NamaCategory string    `gorm:"type:varchar(100);uniqueIndex;not null" json:"nama_category"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	Products     []Product `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;foreignKey:CategoryID" json:"products,omitempty"`
}

type Product struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	TokoID        uint      `gorm:"not null;index" json:"toko_id"`
	CategoryID    uint      `gorm:"not null;index" json:"category_id"`
	NamaProduk    string    `gorm:"type:varchar(150);not null" json:"nama_produk"`
	Slug          string    `gorm:"type:varchar(200);uniqueIndex" json:"slug"`
	HargaReseller int64     `gorm:"not null" json:"harga_reseler"`
	HargaKonsumen int64     `gorm:"not null" json:"harga_konsumen"`
	Stok          int       `gorm:"not null;default:0" json:"stok"`
	Deskripsi     string    `gorm:"type:text" json:"deskripsi"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	Toko          *Store    `gorm:"foreignKey:TokoID" json:"toko,omitempty"`
	Category      *Category `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
}

type Transaction struct {
	ID          uint              `gorm:"primaryKey" json:"id"`
	UserID      uint              `gorm:"not null;index" json:"user_id"`
	AlamatID    uint              `gorm:"not null;index" json:"alamat_id"`
	HargaTotal  int64             `gorm:"not null" json:"harga_total"`
	KodeInvoice string            `gorm:"type:varchar(50);uniqueIndex" json:"kode_invoice"`
	MethodBayar string            `gorm:"type:varchar(50)" json:"method_bayar"`
	Status      string            `gorm:"type:varchar(50);default:'pending'" json:"status"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
	User        *User             `gorm:"foreignKey:UserID" json:"-"`
	AlamatKirim *Address          `gorm:"foreignKey:AlamatID" json:"alamat_kirim,omitempty"`
	DetailTrx   []DetailTransaksi `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;foreignKey:TransactionID" json:"detail_trx,omitempty"`
}

type DetailTransaksi struct {
	ID            uint         `gorm:"primaryKey" json:"id"`
	TransactionID uint         `gorm:"not null;index" json:"transaction_id"`
	ProductID     uint         `gorm:"not null;index" json:"product_id"`
	Kuantitas     int          `gorm:"not null" json:"kuantitas"`
	HargaTotal    int64        `gorm:"not null" json:"harga_total"`
	CreatedAt     time.Time    `json:"created_at"`
	UpdatedAt     time.Time    `json:"updated_at"`
	Transaction   *Transaction `gorm:"foreignKey:TransactionID" json:"-"`
	Product       *Product     `gorm:"foreignKey:ProductID" json:"product,omitempty"`
}

type ProductLog struct {
	ID            uint         `gorm:"primaryKey" json:"id"`
	TransactionID uint         `gorm:"not null;index" json:"transaction_id"`
	ProductID     uint         `gorm:"not null;index" json:"product_id"`
	ProductName   string       `gorm:"type:varchar(150);not null" json:"product_name"`
	Price         int64        `gorm:"not null" json:"price"`
	Quantity      int          `gorm:"not null" json:"quantity"`
	CreatedAt     time.Time    `json:"created_at"`
	Transaction   *Transaction `gorm:"foreignKey:TransactionID" json:"-"`
}

type Province struct {
	ID   string `gorm:"primaryKey" json:"id"`
	Name string `json:"name"`
}

type City struct {
	ID         string `gorm:"primaryKey" json:"id"`
	ProvinceID string `json:"province_id"`
	Name       string `json:"name"`
}

type District struct {
	ID     string `gorm:"primaryKey" json:"id"`
	CityID string `json:"city_id"`
	Name   string `json:"name"`
}
