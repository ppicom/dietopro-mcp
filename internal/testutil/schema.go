package testutil

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

type schema map[string]map[string]string

func expandFields(groups schema) schema {
	for _, fields := range groups {
		for names, kind := range fields {
			if strings.Contains(names, " ") {
				delete(fields, names)
				for _, name := range strings.Fields(names) {
					fields[name] = kind
				}
			}
		}
	}
	return groups
}

var planSchema = expandFields(schema{
	"plan": {"id": "number", "created updated updated_by_paciente comentarios": "string", "paciente": "patient", "dietas": "[]day"},
	"patient": {
		"id": "number", "first_name family_name mobile_phone locale": "string", "owner": "owner", "eni": "intake", "charlas": "[]scalar",
		"hide_quantities hide_medidas_caseras hide_equivalent hide_seguimientos show_recommendations invisible online": "bool",
	},
	"owner": {
		"id": "number", "email first_name family_name mobile_phone locale titulacion domain num_colegiacion": "string",
		"isProNewLicense show_patologia_recommendations show_objetivo_tratamiento_recommendations show_estado_fisiologico_recommendations": "bool",
		"show_estilo_alimentacion_recommendations eni_in_app is_weekday_text chat_available show_mi_dietista_section":                      "bool",
		"show_recommendations_section show_contact_section plan_pdf_hidden_to_paciente":                                                    "bool", "nombre_ingestas": "[]label",
	},
	"label":  {"id": "number", "ingesta_type ingesta_name": "string"},
	"intake": {"training_icon motivo_visita": "string", "objetivo_tratamiento": "goal", "estilo_alimentacion": "named", "patologias": "[]scalar", "dias": "[]empty"},
	"goal":   {"id": "number", "nombre mensaje_usuario": "string"},
	"named":  {"id": "number", "nombre": "string"},
	"day":    {"id": "number", "nombre_horario": "string", "desayuno tentempie1 tentempie2 comida merienda1 merienda2 cena recena1 recena2": "meal"},
	"meal":   {"id": "number", "hora type": "string", "subingestas": "[]item"},
	"item":   {"id": "number", "changed_by_paciente": "bool", "suplemento_cantidad": "dose", "plato": "dish"},
	"dose":   {"cantidad": "number", "suplemento": "name"},
	"name":   {"nombre": "string"},
	"dish": {
		"id vet100 vet_racion energia etanol glucidos_totales polisacaridos azucares azucares_anadidos fibra grasas_totales":                               "number",
		"agmi agpi ags colesterol proteinas_totales proteinas_animales proteinas_vegetales iodo sodio potasio calcio magnesio fosforo hierro zinc selenio": "number",
		"vit_b1 vit_b2 vit_b6 vit_b12 vit_folato vit_niacina vit_c vit_a vit_d vit_e":                                                                      "number",
		"alimento_cantidades": "[]ingredient", "alergenos": "[]string", "super_plato": "recipe", "talla_plato": "empty", "is_custom": "bool",
	},
	"recipe": {
		"id duracion comensales rating": "number", "nombre observaciones receta thumbnail": "string",
		"dificultad_plato": "empty", "platos": "[]variant", "favorite": "bool",
	},
	"variant": {
		"id vet100 vetRacion energia etanol glucidosTotales polisacaridos azucares azucaresAnadidos fibra grasasTotales":                                "number",
		"agmi agpi ags colesterol proteinasTotales proteinasAnimales proteinasVegetales iodo sodio potasio calcio magnesio fosforo hierro zinc selenio": "number",
		"vitB1 vitB2 vitB6 vitB12 vitFolato vitNiacina vitC vitA vitD vitE":                                                                             "number",
		"alimentoCantidades": "[]ingredient", "alergenos": "[]string", "tallaPlato": "empty", "isCustom": "bool",
	},
	"ingredient": {"cantidad": "number", "medida_casera medidaCasera": "string", "alimento": "food"},
	"food": {
		"id porcion_comestible energia glucidos_totales proteinas_totales grasas_totales": "number",
		"nombre thumbnail": "string", "grupo_alimento": "group", "super_grupo_alimento": "name",
	},
	"group": {"nombre": "string", "id": "number", "super_grupo_alimento": "name"},
	"empty": {},
})

func checkField(value any, kind, path string) error {
	switch v := value.(type) {
	case nil:
		return nil
	case map[string]any:
		if fields, ok := planSchema[kind]; ok {
			for key, child := range v {
				childKind := fields[key]
				if childKind == "" {
					return fmt.Errorf("unknown field at %s.%q", path, key)
				}
				if err := checkField(child, childKind, path+"."+key); err != nil {
					return err
				}
			}
			return nil
		}
	case []any:
		if element, ok := strings.CutPrefix(kind, "[]"); ok {
			for i, child := range v {
				if err := checkField(child, element, fmt.Sprintf("%s[%d]", path, i)); err != nil {
					return err
				}
			}
			return nil
		}
	case string:
		if kind == "string" || kind == "scalar" {
			return nil
		}
	case bool:
		if kind == "bool" || kind == "scalar" {
			return nil
		}
	case float64:
		if kind == "number" || kind == "scalar" {
			return nil
		}
	}
	return fmt.Errorf("expected %s at %s", kind, path)
}

func checkSchema(data []byte) error {
	var plan map[string]any
	if json.Unmarshal(data, &plan) != nil {
		return errors.New("invalid plan JSON")
	}
	return checkField(plan, "plan", "plan")
}
