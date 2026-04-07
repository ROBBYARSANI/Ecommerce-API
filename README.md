# E-Commerce API - Production-Ready Backend

## ✅ Project Status: FULLY OPERATIONAL

Backend REST API untuk sistem e-commerce sederhana dengan Clean Architecture, JWT Authentication, dan Role-Based Access Control.

---

## 🎯 Features Implemented

### ✅ 1. Authentication Service
- **POST /register** - Register user dengan auto-create store
  - Email & phone unik (database constraints)
  - Password hashed dengan bcrypt
  - Auto-create store untuk setiap user
  
- **POST /login** - Login & get JWT token
  - JWT valid 24 jam
  - Return user data + token

### ✅ 2. User Profile Service  
- **GET /api/profile** - Get user profil (Protected)
- **PUT /api/profile** - Update profil (Protected)
  - Owner-only access verification

### ✅ 3. Address Service (Protected)
- **POST /api/addresses** - Create address
- **GET /api/addresses** - List addresses (pagination)
- **GET /api/addresses/:id** - Get single address
- **PUT /api/addresses/:id** - Update address (owner-only)
- **DELETE /api/addresses/:id** - Delete address (owner-only)

### ✅ 4. Category Service (Admin-Only)
- **POST /admin/categories** - Create category
- **GET /admin/categories** - List categories (pagination)
- **GET /admin/categories/:id** - Get single category
- **PUT /admin/categories/:id** - Update category
- **DELETE /admin/categories/:id** - Delete category

### ✅ 5. Core Features
- ✅ JWT Authentication middleware
- ✅ Role-based access control (admin/user)
- ✅ Owner-only data access enforcement
- ✅ Pagination & filtering
- ✅ Proper HTTP status codes
- ✅ Error handling
- ✅ Database migrations (GORM AutoMigrate)

---

## 🏗️ Architecture: Clean Architecture

```
cmd/api/main.go                    # Entry point
│
internal/
├── config/
│   └── config.go                 # Load .env config
├── entity/
│   ├── user.go                   # User + Store
│   └── entities.go               # Address, Category, Product, Transaction, ProductLog
├── repository/mysql/
│   ├── user_repository.go        # User CRUD
│   ├── store_repository.go       # Store CRUD
│   ├── address_repository.go     # Address CRUD
│   └── category_repository.go    # Category CRUD
├── usecase/
│   ├── user_usecase.go           # Auth logic
│   ├── address_usecase.go        # Address business logic
│   └── category_usecase.go       # Category business logic
└── delivery/http/
    ├── handler/
    │   ├── auth_handler.go       # Register & Login
    │   ├── user_handler.go       # Profile management
    │   ├── address_handler.go    # Address CRUD handlers
    │   ├── category_handler.go   # Category CRUD handlers
    │   └── product_handler.go    # Placeholder
    └── middleware/
        └── auth_middleware.go    # JWT validation + AdminOnly middleware
```

---

## 🚀 Quick Start

### 1. Database Setup
```bash
# Create database
mysql -u root
CREATE DATABASE ecommerce;
CREATE USER 'ecommerce'@'localhost' IDENTIFIED BY 'password';
GRANT ALL PRIVILEGES ON ecommerce.* TO 'ecommerce'@'localhost';
FLUSH PRIVILEGES;
```

### 2. Environment Variables (.env)
```env
APP_NAME=ecommerce-api
PORT=8080
DB_USER=ecommerce
DB_PASS=password
DB_HOST=127.0.0.1
DB_PORT=3306
DB_NAME=ecommerce
JWT_SECRET=your-super-secret-key
```

### 3. Run Server
```bash
cd /home/robby/Documents/dev/Golang-BackEnd-API
go mod tidy
go run cmd/api/main.go

# Server running at http://localhost:8080
```

---

## 📚 API Endpoints

### Public Routes
```bash
# Register
POST /register
Content-Type: application/json
{
  "name": "John Doe",
  "email": "john@example.com",
  "phone": "123456789",
  "password": "password123"
}

# Login
POST /login
{
  "email": "john@example.com",
  "password": "password123"
}

# Health check
GET /health
```

### Protected Routes (User)
```bash
# Get profile
GET /api/profile
Authorization: Bearer <JWT_TOKEN>

# Update profile
PUT /api/profile
{
  "name": "Updated Name",
  "phone": "987654321"
}

# Create address
POST /api/addresses
{
  "label": "Home",
  "street": "123 Main St",
  "city": "Jakarta",
  "state": "DKI Jakarta",
  "zip_code": "12345",
  "country": "Indonesia",
  "is_default": true
}

# List addresses (pagination)
GET /api/addresses?page=1&limit=10

# Get address
GET /api/addresses/:id

# Update address
PUT /api/addresses/:id
{
  "label": "Office",
  "city": "Bandung"
}

# Delete address
DELETE /api/addresses/:id
```

### Admin Routes (Admin-Only)
```bash
# Create category
POST /admin/categories
Authorization: Bearer <ADMIN_JWT_TOKEN>
{
  "name": "Electronics"
}

# List categories (pagination)
GET /admin/categories?page=1&limit=10

# Get category
GET /admin/categories/:id

# Update category
PUT /admin/categories/:id
{
  "name": "Updated Category"
}

# Delete category
DELETE /admin/categories/:id
```

---

## 🔐 Security Features

✅ **Password Hashing**: bcrypt dengan 10 rounds
✅ **JWT Authentication**: 24-hour expiration
✅ **Role-Based Access**: admin & user roles
✅ **Owner-Only Access**: Users can't access/modify other users' data
✅ **Database Constraints**: Unique email, phone; foreign keys
✅ **HTTP Status Codes**: Proper error responses (400, 401, 403, 404, 500)

---

## 📊 Database Schema

### Users Table
- id (PK)
- name
- email (UNIQUE)
- phone (UNIQUE)
- password (hashed)
- role (admin/user)
- created_at, updated_at

### Stores Table
- id (PK)
- user_id (FK, UNIQUE)
- name
- created_at, updated_at

### Addresses Table
- id (PK)
- user_id (FK)
- label, street, city, state, zip_code, country
- is_default
- created_at, updated_at

### Categories Table
- id (PK)
- name (UNIQUE)
- created_at, updated_at

### Products, Transactions, ProductLogs
(Tables ready for implementation)

---

## 🧪 Testing

### Using curl
```bash
# Register
curl -X POST http://localhost:8080/register \
  -H "Content-Type: application/json" \
  -d '{
    "name":"John Doe",
    "email":"john@example.com",
    "phone":"123456789",
    "password":"password123"
  }'

# Login & save token
TOKEN=$(curl -s -X POST http://localhost:8080/login \
  -H "Content-Type: application/json" \
  -d '{"email":"john@example.com","password":"password123"}' | jq -r '.token')

# Get profile
curl http://localhost:8080/api/profile \
  -H "Authorization: Bearer $TOKEN"

# Create address
curl -X POST http://localhost:8080/api/addresses \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"label":"Home","street":"123 Main St","city":"Jakarta","state":"DKI","zip_code":"12345","country":"Indonesia"}'
```

### Using Postman
- Import endpoints above
- Set `Authorization: Bearer <token>` header
- Test each endpoint

---

## 🔗 Database Verification

```bash
mysql -u ecommerce -ppassword ecommerce

SHOW TABLES;
SELECT * FROM users;
SELECT * FROM stores;
SELECT * FROM addresses;
SELECT * FROM categories;
```

---

## 📈 Next Steps (Optional Enhancements)

### Product Service
- [ ] Create product repository & usecase
- [ ] Add CRUD handlers
- [ ] Image upload functionality
- [ ] Pagination & filtering

### Transaction Service
- [ ] Create transaction repository & usecase
- [ ] Product log snapshot on transaction
- [ ] Transaction list with filtering

### Additional Features
- [ ] Request validation (go-playground/validator)
- [ ] Logging middleware (logrus/zap)
- [ ] Unit tests & integration tests
- [ ] Docker & docker-compose
- [ ] API documentation (Swagger)
- [ ] Rate limiting
- [ ] CORS middleware

---

## 🛠️ Tech Stack

| Component | Version |
|-----------|---------|
| Go | 1.25 |
| Gin | v1.12.0 |
| GORM | v1.31.1 |
| MySQL | 5.7+ |
| JWT | v5.3.1 |
| bcrypt | - |
| godotenv | v1.5.1 |

---

## 📝 Notes

- **Production**: Set `JWT_SECRET` to strong random value
- **Performance**: Consider adding DB indexes on user_id, email
- **Scaling**: Separate read/write DB, implement caching, add API gateway
- **Monitoring**: Add logging, metrics, health checks

---

## ✨ Status: READY FOR DEVELOPMENT

Fondasi API sudah solid dengan:
- ✅ Complete authentication & authorization
- ✅ User profile management
- ✅ Address CRUD with pagination
- ✅ Admin-only category management
- ✅ Clean Architecture principles
- ✅ Production-ready error handling

**Next focus**: Implement Product & Transaction services following the same pattern.
