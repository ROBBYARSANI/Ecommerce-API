package usecase

import (
	"errors"
	"time"

	"github.com/robby/ecommerce-api/internal/entity"
	"github.com/robby/ecommerce-api/internal/repository/mysql"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type UserUsecase interface {
	Register(req RegisterRequest) (*RegisterResponse, error)
	Login(req LoginRequest) (*LoginResponse, error)
	GetProfile(userID uint) (*entity.User, error)
	UpdateProfile(userID uint, req UpdateProfileRequest) error
}

type userUsecase struct {
	userRepo  mysql.UserRepository
	storeRepo mysql.StoreRepository
	jwtSecret string
}

type RegisterRequest struct {
	Nama         string `json:"nama" validate:"required"`
	Email        string `json:"email" validate:"required,email"`
	NoTelp       string `json:"no_telp" validate:"required"`
	KataSandi    string `json:"kata_sandi" validate:"required,min=6"`
	TanggalLahir string `json:"tanggal_lahir"`
	Pekerjaan    string `json:"pekerjaan"`
	IdProvinsi   string `json:"id_provinsi"`
	IdKota       string `json:"id_kota"`
}

type RegisterResponse struct {
	User  *entity.User `json:"user"`
	Token string       `json:"token"`
}

type LoginRequest struct {
	NoTelp    string `json:"no_telp" validate:"required"`
	KataSandi string `json:"kata_sandi" validate:"required"`
}

type LoginResponse struct {
	User  *entity.User `json:"user"`
	Token string       `json:"token"`
}

type UpdateProfileRequest struct {
	Nama   string `json:"nama"`
	NoTelp string `json:"no_telp"`
}

func NewUserUsecase(userRepo mysql.UserRepository, storeRepo mysql.StoreRepository, jwtSecret string) UserUsecase {
	return &userUsecase{
		userRepo:  userRepo,
		storeRepo: storeRepo,
		jwtSecret: jwtSecret,
	}
}

func (u *userUsecase) Register(req RegisterRequest) (*RegisterResponse, error) {
	// Check if email exists
	existing, err := u.userRepo.GetByEmail(req.Email)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, errors.New("email already exists")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.KataSandi), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// Create user
	user := &entity.User{
		Nama:         req.Nama,
		Email:        req.Email,
		NoTelp:       req.NoTelp,
		KataSandi:    string(hashedPassword),
		Role:         "user",
		TanggalLahir: req.TanggalLahir,
		Pekerjaan:    req.Pekerjaan,
		IdProvinsi:   req.IdProvinsi,
		IdKota:       req.IdKota,
	}

	if err := u.userRepo.Create(user); err != nil {
		return nil, err
	}

	// Create store automatically
	store := &entity.Store{
		UserID:   user.ID,
		NamaToko: req.Nama + "'s Store",
	}
	if err := u.storeRepo.Create(store); err != nil {
		return nil, err
	}

	// Generate JWT
	token, err := u.generateToken(user.ID, user.Role)
	if err != nil {
		return nil, err
	}

	return &RegisterResponse{
		User:  user,
		Token: token,
	}, nil
}

func (u *userUsecase) Login(req LoginRequest) (*LoginResponse, error) {
	user, err := u.userRepo.GetByPhone(req.NoTelp)
	if err != nil {
		return nil, errors.New("invalid credentials")
	}
	if user == nil {
		return nil, errors.New("invalid credentials")
	}

	// Check password
	if err := bcrypt.CompareHashAndPassword([]byte(user.KataSandi), []byte(req.KataSandi)); err != nil {
		return nil, errors.New("invalid credentials")
	}

	// Generate JWT
	token, err := u.generateToken(user.ID, user.Role)
	if err != nil {
		return nil, err
	}

	return &LoginResponse{
		User:  user,
		Token: token,
	}, nil
}

func (u *userUsecase) GetProfile(userID uint) (*entity.User, error) {
	return u.userRepo.GetByID(userID)
}

func (u *userUsecase) UpdateProfile(userID uint, req UpdateProfileRequest) error {
	user, err := u.userRepo.GetByID(userID)
	if err != nil {
		return err
	}
	if user == nil {
		return errors.New("user not found")
	}

	if req.Nama != "" {
		user.Nama = req.Nama
	}
	if req.NoTelp != "" {
		user.NoTelp = req.NoTelp
	}

	return u.userRepo.Update(user)
}

func (u *userUsecase) generateToken(userID uint, role string) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"role":    role,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
		"iat":     time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(u.jwtSecret))
}
