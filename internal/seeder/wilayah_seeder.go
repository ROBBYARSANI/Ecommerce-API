package seeder

import (
"encoding/json"
"fmt"
"io"
"log"
"net/http"
"time"

"github.com/robby/ecommerce-api/internal/entity"
"gorm.io/gorm"
)

const (
provincesURL = "https://www.emsifa.com/api-wilayah-indonesia/api/provinces.json"
citiesURL    = "https://www.emsifa.com/api-wilayah-indonesia/api/regencies/%s.json"
districtsURL = "https://www.emsifa.com/api-wilayah-indonesia/api/districts/%s.json"
)

type ProvinceResponse struct {
ID   string `json:"id"`
Name string `json:"name"`
}

type CityResponse struct {
ID         string `json:"id"`
ProvinceID string `json:"province_id"`
Name       string `json:"name"`
}

type DistrictResponse struct {
ID     string `json:"id"`
CityID string `json:"regency_id"`
Name   string `json:"name"`
}

var httpClient = &http.Client{
Timeout: 10 * time.Second,
}

func SeedWilayahIndonesia(db *gorm.DB) error {
log.Println("Seeding wilayah Indonesia data...")

var provinceCount int64
db.Model(&entity.Province{}).Count(&provinceCount)
if provinceCount > 0 {
log.Println("Wilayah data already exists, skipping")
return nil
}

if err := seedProvinces(db); err != nil {
return fmt.Errorf("failed to seed provinces: %w", err)
}

if err := seedCities(db); err != nil {
return fmt.Errorf("failed to seed cities: %w", err)
}

if err := seedDistricts(db); err != nil {
return fmt.Errorf("failed to seed districts: %w", err)
}

log.Println("Wilayah Indonesia data seeded successfully")
return nil
}

func seedProvinces(db *gorm.DB) error {
body, err := fetchFromAPI(provincesURL)
if err != nil {
return err
}

var provinces []ProvinceResponse
if err := json.Unmarshal(body, &provinces); err != nil {
return fmt.Errorf("failed to unmarshal provinces: %w", err)
}

for _, prov := range provinces {
province := &entity.Province{
ID:   prov.ID,
Name: prov.Name,
}
if err := db.Create(province).Error; err != nil {
log.Printf("Warning: failed to create province %s: %v", prov.Name, err)
}
}

log.Printf("Seeded %d provinces", len(provinces))
return nil
}

func seedCities(db *gorm.DB) error {
var provinces []entity.Province
if err := db.Find(&provinces).Error; err != nil {
return fmt.Errorf("failed to fetch provinces: %w", err)
}

totalCities := 0
for _, prov := range provinces {
url := fmt.Sprintf(citiesURL, prov.ID)
body, err := fetchFromAPI(url)
if err != nil {
log.Printf("Warning: failed to fetch cities for province %s: %v", prov.Name, err)
continue
}

var cities []CityResponse
if err := json.Unmarshal(body, &cities); err != nil {
log.Printf("Warning: failed to unmarshal cities for province %s: %v", prov.Name, err)
continue
}

for _, city := range cities {
c := &entity.City{
ID:         city.ID,
ProvinceID: prov.ID,
Name:       city.Name,
}
if err := db.Create(c).Error; err != nil {
log.Printf("Warning: failed to create city %s: %v", city.Name, err)
}
}
totalCities += len(cities)
}

log.Printf("Seeded %d cities", totalCities)
return nil
}

func seedDistricts(db *gorm.DB) error {
var cities []entity.City
if err := db.Find(&cities).Error; err != nil {
return fmt.Errorf("failed to fetch cities: %w", err)
}

totalDistricts := 0
for _, city := range cities {
url := fmt.Sprintf(districtsURL, city.ID)
body, err := fetchFromAPI(url)
if err != nil {
log.Printf("Warning: failed to fetch districts for city %s: %v", city.Name, err)
continue
}

var districts []DistrictResponse
if err := json.Unmarshal(body, &districts); err != nil {
log.Printf("Warning: failed to unmarshal districts for city %s: %v", city.Name, err)
continue
}

for _, dist := range districts {
d := &entity.District{
ID:     dist.ID,
CityID: city.ID,
Name:   dist.Name,
}
if err := db.Create(d).Error; err != nil {
log.Printf("Warning: failed to create district %s: %v", dist.Name, err)
}
}
totalDistricts += len(districts)
}

log.Printf("Seeded %d districts", totalDistricts)
return nil
}

func fetchFromAPI(url string) ([]byte, error) {
resp, err := httpClient.Get(url)
if err != nil {
return nil, fmt.Errorf("failed to fetch from %s: %w", url, err)
}
defer resp.Body.Close()

if resp.StatusCode != http.StatusOK {
return nil, fmt.Errorf("API returned status %d", resp.StatusCode)
}

body, err := io.ReadAll(resp.Body)
if err != nil {
return nil, fmt.Errorf("failed to read response: %w", err)
}

return body, nil
}
