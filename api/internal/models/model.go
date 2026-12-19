package models

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type User struct {
	ID       uuid.UUID `gorm:"type:uuid;primaryKey"`
	Name     string    `gorm:"not null"`
	Email    string    `gorm:"unique;not null"`
	Password string    `gorm:"not null"`
	
	// Relaton
	Wallet   Wallet    // One-to-One 
	Carts    []Cart    // One-to-Many 
}

type Seller struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	Name      string    `gorm:"not null"`
	Email     string    `gorm:"unique;not null"`
	Password  string    `gorm:"not null"`
	
	// Relaton
	Products  []Product // One-to-Many 
}

type Product struct {
	ID                 uuid.UUID `gorm:"type:uuid;primaryKey"`
	SellerID           uuid.UUID `gorm:"type:uuid;not null"` // Foreign Key ke Seller
	Product_Name       string    `gorm:"not null"`
	Product_Description *string  `gorm:"type:text"`          // Nullable 
	Product_Stock      int       `gorm:"default:0"`
	Product_Price      int       `gorm:"default:0"`
}

type Product_Catalog struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey"`
	Catalog_Name string    `gorm:"not null"`
}

type Cart struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID    uuid.UUID `gorm:"type:uuid;not null"` // Milik siapa keranjang ini?
	ProductID uuid.UUID `gorm:"type:uuid;not null"` // Produk apa yang dimasukkan?
	Quantity  int       `gorm:"default:1"`          // Jumlah produk
}

type Wallet struct {
	ID     uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID uuid.UUID `gorm:"type:uuid;not null;unique"` // Milik siapa dompet ini? (One-to-One)
	Saldo  float64   `gorm:"default:0"`    // Saldo pakai float64 agar akurat untuk uang
}

// --- GORM HOOKS (Auto generate UUID sebelum data disimpan) ---

func (u *User) BeforeCreate(tx *gorm.DB) (err error) {
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	return
}

func (s *Seller) BeforeCreate(tx *gorm.DB) (err error) {
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}
	return
}

func (p *Product) BeforeCreate(tx *gorm.DB) (err error) {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	return
}

func (c *Cart) BeforeCreate(tx *gorm.DB) (err error) {
	if c.ID == uuid.Nil {
		c.ID = uuid.New()
	}
	return
}

func (w *Wallet) BeforeCreate(tx *gorm.DB) (err error) {
	if w.ID == uuid.Nil {
		w.ID = uuid.New()
	}
	return
}


//  Seed Data

func CreateUser (db *gorm.DB	) {

	ctx := context.Background()

	pass := []byte("password")

	hashed, err := bcrypt.GenerateFromPassword(pass, 10) 
	if err != nil {
		panic(err)
	}

	users := []*User{
		{
			Name: "Xianyu 1",
			Email: "xianyu@mail.com",
			Password: string(hashed),
		},
		{
			Name: "Sandra 2",
			Email: "sandra@mail.com",
			Password: string(hashed),
		},
		{
			Name: "Jack 3",
			Email: "jack@mail.com",
			Password: string(hashed),
		},
		{
			Name: "Norman 4",
			Email: "norman@mail.com",
			Password: string(hashed),
		},
		{
			Name: "Ling 5",
			Email: "ling@mail.com",
			Password: string(hashed),
		},
		{
			Name: "Nolan 6",
			Email: "nolan@mail.com",
			Password: string(hashed),
		},
		{
			Name: "Saber 7",
			Email: "saber@mail.com",
			Password: string(hashed),
		},
		{
			Name: "Lunox 8",
			Email: "lunox@mail.com",
			Password: string(hashed),
		},
		{
			Name: "Cassmire 9",
			Email: "Cass@mail.com",
			Password: string(hashed),
		},
		{
			Name: "Natalia 10",
			Email: "Natalia@mail.com",
			Password: string(hashed),
		},
	}	



	
	for _, u := range users{
		record := u
		result:= db.WithContext(ctx).Where("email = ?", u.Email).FirstOrCreate(&record)

		if result.Error != nil {
		panic(result.Error)
	}

	}
	


	fmt.Printf("User Seed Created ✅")
}

