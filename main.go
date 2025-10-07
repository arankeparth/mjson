package main

import (
	"encoding/json"
	"fmt"
	"mjson/cmd"
	"reflect"
	"strings"
)

type Condition struct {
	Field    string   `json:"field"`
	Operator string   `json:"operator"` // "IN" or "NOT IN"
	Values   []string `json:"values"`
}

type RuleDocument struct {
	Rules         []Condition `json:"rules"`
	Configuration []Config    `json:"configuration"`
	Description   string      `json:"description"`
	IsEnabled     bool        `json:"isEnabled"`
	Version       int         `json:"__v"`
}

type Config struct {
	IsSilent        bool   `bson:"isSilent" json:"isSilent"`
	IsHidden        bool   `bson:"isHidden" json:"isHidden"`
	IsOpenable      bool   `bson:"isOpenable" json:"isOpenable"`
	IsUninstallable bool   `bson:"isUninstallable" json:"isUninstallable"`
	ClearData       bool   `bson:"clearData" json:"clearData"`
	Reboot          bool   `bson:"reboot" json:"reboot"`
	Package         string `bson:"package" json:"package"`
	Action          string `bson:"action" json:"action"`
	VersionCode     string `bson:"versionCode" json:"versionCode"`
	IsBlocked       bool   `bson:"isBlocked" json:"isBlocked"`
	IsLatest        bool   `bson:"isLatest" json:"isLatest"`
	UninstallFirst  bool   `bson:"uninstallFirst" json:"uninstallFirst"`
}

func createParser(obj interface{}, path string, structs *string, index *int) string {
	t := reflect.TypeOf(obj)

	if t.Kind() == reflect.Struct {
		*structs += "\n" + giveStructString(obj, *index)
		sname := t.Name()
		*index += 1
		ret := `func (obj ` + sname + `) string { ret := "{"` + "\n"
		typ := reflect.TypeOf(obj)
		val := reflect.ValueOf(obj)
		for i := 0; i < val.NumField(); i++ {
			field := typ.Field(i)
			value := val.Field(i)

			ret += ` ret += ` + `"\""  + ` + `"` + field.Tag.Get("json") + `"` + `+ "\"" ` + `+":" +` + createParser(value.Interface(), path+"."+field.Name, structs, index) + `obj.` + field.Name + `) + ","` + "\n"
		}
		ret += `ret = string(ret[:len(ret)-1])`
		ret += ` + "}"` + "\n" + `return ret }(`
		return ret
	} else if t.Kind() == reflect.Slice {
		s := reflect.ValueOf(obj)
		sname := reflect.TypeOf(s.Index(0).Interface()).Name()
		val := `func(currObj []` + sname + `) string { ret := "["` + "\n"

		val += `for _, el := range currObj {`

		nestedParser := createParser(s.Index(0).Interface(), "", structs, index)

		val += `ret += ` + nestedParser + `el) + ","`
		val += `}
		if ret != "" {
			ret = ret[:len(ret)-1]
		}
		ret += "]"
		return ret
		}(`
		return val
	} else if t.Kind() == reflect.String {

		return `
		func (currObj string) string {

			return ` + `"\""` + ` + strings.Replace(strings.Replace(strings.Replace(strings.Replace(strings.Replace(strings.Replace(currObj, "\"", "\\\"", -1), "\n", "\\n", -1), "\r", "\\r", -1), "\t", "\\t", -1), "", "", -1), "'", "\\\\'", -1) + ` + `"\""` + `
		}(
	`
	} else if t.Kind() == reflect.Int || t.Kind() == reflect.Int8 || t.Kind() == reflect.Int16 || t.Kind() == reflect.Int32 || t.Kind() == reflect.Int64 {

		return `
		func (currObj int) string {
			return  fmt.Sprintf("%d", currObj) 
		}(
			`
	} else if t.Kind() == reflect.Bool {

		return `
		func (currObj bool) string {
			return fmt.Sprintf("%t", currObj)
		}(
			`
	} else if t.Kind() == reflect.Float32 || t.Kind() == reflect.Float64 {

		return `
		func (currObj float64) string {
			return fmt.Sprintf("%f", currObj)
		}(
			`
	}

	return `
		func (currObj interface{}) string {
			return ` + `"\""` + ` + fmt.Sprintf("%v", currObj) + ` + `"\""` + `
		}(
			`
}

func giveStructString(u interface{}, index int) string {
	t := reflect.TypeOf(u)

	// Build struct definition
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("type %s struct {\n", t.Name()))
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		jsonTag := f.Tag.Get("json")
		if jsonTag == "" {
			jsonTag = f.Name
		}
		if f.Type.Kind() == reflect.Slice {
			elemType := f.Type.Elem()
			sb.WriteString(fmt.Sprintf("\t%s []%s `json:\"%s\"`\n", f.Name, elemType.Name(), jsonTag))
		} else {
			sb.WriteString(fmt.Sprintf("\t%s %s `json:\"%s\"`\n", f.Name, f.Type.Name(), jsonTag))
		}
	}
	sb.WriteString("}\n")
	return sb.String()
}

func main() {
	// u := RuleDocument{
	// 	Rules: []Condition{
	// 		{
	// 			Field:    "package",
	// 			Operator: "IN",
	// 			Values:   []string{"com.example.app1", "com.example.app2"},
	// 		},
	// 		{
	// 			Field:    "user",
	// 			Operator: "NOT IN",
	// 			Values:   []string{"guest", "anonymous"},
	// 		},
	// 	},
	// 	Configuration: []Config{
	// 		{
	// 			IsSilent:        true,
	// 			IsHidden:        false,
	// 			IsOpenable:      true,
	// 			IsUninstallable: false,
	// 			ClearData:       false,
	// 			Reboot:          true,
	// 			Package:         "com.example.app1",
	// 			Action:          "install",
	// 			VersionCode:     "1.0.0",
	// 			IsBlocked:       false,
	// 			IsLatest:        true,
	// 			UninstallFirst:  false,
	// 		},
	// 		{
	// 			IsSilent:        false,
	// 			IsHidden:        true,
	// 			IsOpenable:      false,
	// 			IsUninstallable: true,
	// 			ClearData:       true,
	// 			Reboot:          false,
	// 			Package:         "com.example.app2",
	// 			Action:          "update",
	// 			VersionCode:     "2.3.1",
	// 			IsBlocked:       false,
	// 			IsLatest:        false,
	// 			UninstallFirst:  true,
	// 		},
	// 	},
	// 	Description: `Sample rule document for testing, "hi"`,
	// 	IsEnabled:   true,
	// 	Version:     1,
	// }

	// index := 1

	// structs := ""

	// parser := createParser(u, "", &structs, &index)
	// // Conditional imports
	// imports := "\t\"fmt\"\n"
	// t := reflect.TypeOf(u)
	// param := ""
	// if t.Kind() == reflect.Struct {
	// 	param = "obj"
	// }

	// goCode := fmt.Sprintf(`
	// 	package cmd

	// 	import (
	// 	%s
	// 	"strings"
	// 	)

	// 	%s

	// 	func Marshal(obj %s) string {
	// 		return %s
	// 	}
	// 	`, imports, structs, t.Name(), parser+param+")")

	// err := os.WriteFile("./cmd/generated.go", []byte(goCode), 0644)
	// if err != nil {
	// 	fmt.Println("Error writing file:", err)
	// }
	u2 := cmd.RuleDocument{
		Rules: []cmd.Condition{
			{
				Field:    "package",
				Operator: "IN",
				Values:   []string{"com.example.app1", "com.example.app2"},
			},
			{
				Field:    "user",
				Operator: "NOT IN",
				Values:   []string{"guest", "anonymous"},
			},
		},
		Configuration: []cmd.Config{
			{
				IsSilent:        true,
				IsHidden:        false,
				IsOpenable:      true,
				IsUninstallable: false,
				ClearData:       false,
				Reboot:          true,
				Package:         "com.example.app1",
				Action:          "install",
				VersionCode:     "1.0.0",
				IsBlocked:       false,
				IsLatest:        true,
				UninstallFirst:  false,
			},
			{
				IsSilent:        false,
				IsHidden:        true,
				IsOpenable:      false,
				IsUninstallable: true,
				ClearData:       true,
				Reboot:          false,
				Package:         "com.example.app2",
				Action:          "update",
				VersionCode:     "2.3.1",
				IsBlocked:       false,
				IsLatest:        false,
				UninstallFirst:  true,
			},
		},
		Description: `Sample rule document for testing, "hi there" he said, 'and`,
		IsEnabled:   true,
		Version:     1,
	}
	fmt.Println(cmd.Marshal(u2))
	bs, _ := json.Marshal(u2)
	fmt.Println(string(bs))
}
