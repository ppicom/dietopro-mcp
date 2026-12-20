package testutil

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const fixturePath = "../../testdata/fixtures/plan.json"

func fictionalWeek() []byte {
	const dish = `{"id":%d,"energia":%d,"proteinas_totales":%d,"glucidos_totales":30,"grasas_totales":5,"fibra":4,"hierro":0.0,"alergenos":[],"super_plato":{"id":%d,"nombre":"Cuenco de %s","observaciones":"Mezclar y servir.","comensales":1,"duracion":10,"platos":[]},"alimento_cantidades":[{"cantidad":150,"medida_casera":"1 taza","alimento":{"id":%d,"nombre":"%s","grupo_alimento":{"id":8,"nombre":"Legumbres"},"super_grupo_alimento":{"nombre":"Legumbres "}}},{"cantidad":0,"medida_casera":"Al gusto","alimento":{"id":93,"nombre":"Orégano","super_grupo_alimento":{"nombre":"Otros"}}}]}`
	var days []string
	for day := 1; day <= 7; day++ {
		i := day % 2
		name := []string{"Lentejas", "Garbanzos"}[i]
		plate := fmt.Sprintf(dish, 40+i, 213+i*4, 12+i, 50+i, name, 90+i, name)
		extra := ""
		if day == 1 {
			extra = `,"recena1":{"id":801,"type":"recena1","hora":"22:00","subingestas":[{"id":901,"suplemento_cantidad":{"cantidad":1,"suplemento":{"nombre":"Ejemplo"}}}]}`
		}
		days = append(days, fmt.Sprintf(`{"id":%d,"desayuno":null,"cena":{"id":%d,"type":"cena","hora":"20:00","subingestas":[{"id":%d,"plato":%s}]}%s}`, day, 100+day, 200+day, plate, extra))
	}
	return []byte(`{"id":700,"created":"2025-01-06","updated":"2025-01-07","paciente":{"id":800,"first_name":"Paciente ficticio","hide_quantities":false,"hide_medidas_caseras":false,"owner":{"id":900,"nombre_ingestas":[{"id":1,"ingesta_type":"cena","ingesta_name":"Cena"}]}},"dietas":[
` + strings.Join(days, ",\n") + "\n]}\n")
}

func generateFixture(recording []byte, path string) error {
	if err := validatePlan(recording); err != nil {
		return err
	}
	data := fictionalWeek()
	if err := validatePlan(data); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

func TestPublicFixture(t *testing.T) {
	public, err := os.ReadFile(fixturePath)
	if err != nil || !bytes.Equal(public, fictionalWeek()) {
		t.Fatal("public fixture differs from the fictional week")
	}
	path := filepath.Join(t.TempDir(), "plan.json")
	private := bytes.Replace(public, []byte("Paciente ficticio"), []byte("PRIVATE_SENTINEL"), 1)
	if err := generateFixture(private, path); err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{`"unexpected":"PRIVATE_SENTINEL"`, `"duracion":"PRIVATE_SENTINEL"`} {
		changed := bytes.Replace(private, []byte(`"duracion":10`), []byte(field), 1)
		err := generateFixture(changed, path)
		if err == nil || !strings.Contains(err.Error(), "plato.super_plato") || strings.Contains(err.Error(), "PRIVATE_SENTINEL") {
			t.Fatal("schema drift should report a field path without data")
		}
		got, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(got, public) {
			t.Fatal("public output changed or contains private data")
		}
	}
}
