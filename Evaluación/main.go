package main

import (
	"fmt"
	"time"
)

type Medicine struct {
	name            string
	manufacturer    string
	manufactureDate time.Time
	shelfLife       int
}

func NewMedicine(name, manufacturer string, manufactureDate time.Time, shelfLife int) Medicine {
	m := Medicine{}
	m.SetName(name)
	m.SetManufacturer(manufacturer)
	m.SetManufactureDate(manufactureDate)
	m.SetShelfLife(shelfLife)
	return m
}

func (m *Medicine) GetName() string {
	return m.name
}

func (m *Medicine) SetName(name string) {
	if name != "" {
		m.name = name
	}
}

func (m *Medicine) GetManufacturer() string {
	return m.manufacturer
}

func (m *Medicine) SetManufacturer(manufacturer string) {
	if manufacturer != "" {
		m.manufacturer = manufacturer
	}
}

func (m *Medicine) GetManufactureDate() time.Time {
	return m.manufactureDate
}

func (m *Medicine) SetManufactureDate(date time.Time) {
	if !date.IsZero() {
		m.manufactureDate = date
	}
}

func (m *Medicine) GetShelfLife() int {
	return m.shelfLife
}

func (m *Medicine) SetShelfLife(months int) {
	if months > 0 {
		m.shelfLife = months
	}
}

func (m *Medicine) CalculateExpirationDate() time.Time {
	return m.manufactureDate.AddDate(0, m.shelfLife, 0)
}

type Tablet struct {
	Medicine
	dosePerTablet  int
	isPrescription bool
}

func NewTablet(name, manufacturer string, manufactureDate time.Time, shelfLife, dosePerTablet int, isPrescription bool) Tablet {
	return Tablet{
		Medicine:       NewMedicine(name, manufacturer, manufactureDate, shelfLife),
		dosePerTablet:  dosePerTablet,
		isPrescription: isPrescription,
	}
}

func (t *Tablet) ShowDetails() {
	fmt.Printf("Tableta: %s | Fabricante: %s | Fabricacion: %s | Vida util: %d meses | Dosis: %d mg | Receta: %t\n",
		t.GetName(), t.GetManufacturer(), t.GetManufactureDate().Format("2006-01-02"), t.GetShelfLife(), t.dosePerTablet, t.isPrescription)
}

type Syrup struct {
	Medicine
	volume int
	flavor string
}

func NewSyrup(name, manufacturer string, manufactureDate time.Time, shelfLife, volume int, flavor string) Syrup {
	return Syrup{
		Medicine: NewMedicine(name, manufacturer, manufactureDate, shelfLife),
		volume:   volume,
		flavor:   flavor,
	}
}

func (s *Syrup) ShowDetails() {
	fmt.Printf("Jarabe: %s | Fabricante: %s | Fabricacion: %s | Vida util: %d meses | Volumen: %d ml | Sabor: %s\n",
		s.GetName(), s.GetManufacturer(), s.GetManufactureDate().Format("2006-01-02"), s.GetShelfLife(), s.volume, s.flavor)
}

func main() {
	date1 := time.Date(2025, 1, 15, 0, 0, 0, 0, time.UTC)
	date2 := time.Date(2025, 6, 10, 0, 0, 0, 0, time.UTC)

	tablets := []Tablet{
		NewTablet("Paracetamol", "Genfar", date1, 24, 500, false),
		NewTablet("Amoxicilina", "Bayer", date2, 36, 875, true),
	}

	syrups := []Syrup{
		NewSyrup("Ambroxol", "La Sante", date1, 18, 120, "Fresa"),
		NewSyrup("Loratadina", "MK", date2, 24, 100, "Cereza"),
	}

	fmt.Println("--- INVENTARIO DE MEDICAMENTOS ---")
	for _, t := range tablets {
		t.ShowDetails()
	}
	for _, s := range syrups {
		s.ShowDetails()
	}

	fmt.Println("\n--- ACTUALIZACION DE ATRIBUTO ---")
	tablets[0].SetShelfLife(30)
	fmt.Printf("Nueva vida util de %s: %d meses\n", tablets[0].GetName(), tablets[0].GetShelfLife())

	fmt.Println("\n--- FECHAS DE CADUCIDAD ---")
	for _, t := range tablets {
		fmt.Printf("%s vence el: %s\n", t.GetName(), t.CalculateExpirationDate().Format("2006-01-02"))
	}
	for _, s := range syrups {
		fmt.Printf("%s vence el: %s\n", s.GetName(), s.CalculateExpirationDate().Format("2006-01-02"))
	}
}