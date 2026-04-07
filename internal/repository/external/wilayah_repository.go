package external

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const baseURL = "https://www.emsifa.com/api-wilayah-indonesia/api"

type WilayahRepository interface {
	GetProvinces() ([]Province, error)
	GetCities(provinceID string) ([]City, error)
	GetDistricts(cityID string) ([]District, error)
}

type Province struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type City struct {
	ID         string `json:"id"`
	ProvinceID string `json:"province_id"`
	Name       string `json:"name"`
}

type District struct {
	ID     string `json:"id"`
	CityID string `json:"regency_id"`
	Name   string `json:"name"`
}

type wilayahRepository struct {
	client *http.Client
}

func NewWilayahRepository() WilayahRepository {
	return &wilayahRepository{
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (r *wilayahRepository) GetProvinces() ([]Province, error) {
	url := fmt.Sprintf("%s/provinces.json", baseURL)
	return r.fetchProvinces(url)
}

func (r *wilayahRepository) GetCities(provinceID string) ([]City, error) {
	url := fmt.Sprintf("%s/regencies/%s.json", baseURL, provinceID)
	return r.fetchCities(url)
}

func (r *wilayahRepository) GetDistricts(cityID string) ([]District, error) {
	url := fmt.Sprintf("%s/districts/%s.json", baseURL, cityID)
	return r.fetchDistricts(url)
}

func (r *wilayahRepository) fetchProvinces(url string) ([]Province, error) {
	resp, err := r.client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch provinces: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var provinces []Province
	if err := json.Unmarshal(body, &provinces); err != nil {
		return nil, fmt.Errorf("failed to unmarshal provinces: %w", err)
	}

	return provinces, nil
}

func (r *wilayahRepository) fetchCities(url string) ([]City, error) {
	resp, err := r.client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch cities: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var cities []City
	if err := json.Unmarshal(body, &cities); err != nil {
		return nil, fmt.Errorf("failed to unmarshal cities: %w", err)
	}

	return cities, nil
}

func (r *wilayahRepository) fetchDistricts(url string) ([]District, error) {
	resp, err := r.client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch districts: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var districts []District
	if err := json.Unmarshal(body, &districts); err != nil {
		return nil, fmt.Errorf("failed to unmarshal districts: %w", err)
	}

	return districts, nil
}
