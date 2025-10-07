package cmd

import (
	"fmt"

	"strings"
)

type RuleDocument struct {
	Rules         []Condition `json:"rules"`
	Configuration []Config    `json:"configuration"`
	Description   string      `json:"description"`
	IsEnabled     bool        `json:"isEnabled"`
	Version       int         `json:"__v"`
}

type Condition struct {
	Field    string   `json:"field"`
	Operator string   `json:"operator"`
	Values   []string `json:"values"`
}

type Config struct {
	IsSilent        bool   `json:"isSilent"`
	IsHidden        bool   `json:"isHidden"`
	IsOpenable      bool   `json:"isOpenable"`
	IsUninstallable bool   `json:"isUninstallable"`
	ClearData       bool   `json:"clearData"`
	Reboot          bool   `json:"reboot"`
	Package         string `json:"package"`
	Action          string `json:"action"`
	VersionCode     string `json:"versionCode"`
	IsBlocked       bool   `json:"isBlocked"`
	IsLatest        bool   `json:"isLatest"`
	UninstallFirst  bool   `json:"uninstallFirst"`
}

func Marshal(obj RuleDocument) string {
	return func(obj RuleDocument) string {
		ret := "{"
		ret += "\"" + "rules" + "\"" + ":" + func(currObj []Condition) string {
			ret := "["
			for _, el := range currObj {
				ret += func(obj Condition) string {
					ret := "{"
					ret += "\"" + "field" + "\"" + ":" +
						func(currObj string) string {

							return "\"" + strings.Replace(strings.Replace(strings.Replace(strings.Replace(strings.Replace(strings.Replace(currObj, "\"", "\\\"", -1), "\n", "\\n", -1), "\r", "\\r", -1), "\t", "\\t", -1), "", "", -1), "", "", -1) + "\""
						}(
							obj.Field) + ","
					ret += "\"" + "operator" + "\"" + ":" +
						func(currObj string) string {

							return "\"" + strings.Replace(strings.Replace(strings.Replace(strings.Replace(strings.Replace(strings.Replace(currObj, "\"", "\\\"", -1), "\n", "\\n", -1), "\r", "\\r", -1), "\t", "\\t", -1), "", "", -1), "'", "\\\\'", -1) + "\""
						}(
							obj.Operator) + ","
					ret += "\"" + "values" + "\"" + ":" + func(currObj []string) string {
						ret := "["
						for _, el := range currObj {
							ret +=
								func(currObj string) string {

									return "\"" + strings.Replace(strings.Replace(strings.Replace(strings.Replace(strings.Replace(strings.Replace(currObj, "\"", "\\\"", -1), "\n", "\\n", -1), "\r", "\\r", -1), "\t", "\\t", -1), "", "", -1), "'", "\\\\'", -1) + "\""
								}(
									el) + ","
						}
						if ret != "" {
							ret = ret[:len(ret)-1]
						}
						ret += "]"
						return ret
					}(obj.Values) + ","
					ret = string(ret[:len(ret)-1]) + "}"
					return ret
				}(el) + ","
			}
			if ret != "" {
				ret = ret[:len(ret)-1]
			}
			ret += "]"
			return ret
		}(obj.Rules) + ","
		ret += "\"" + "configuration" + "\"" + ":" + func(currObj []Config) string {
			ret := "["
			for _, el := range currObj {
				ret += func(obj Config) string {
					ret := "{"
					ret += "\"" + "isSilent" + "\"" + ":" +
						func(currObj bool) string {
							return fmt.Sprintf("%t", currObj)
						}(
							obj.IsSilent) + ","
					ret += "\"" + "isHidden" + "\"" + ":" +
						func(currObj bool) string {
							return fmt.Sprintf("%t", currObj)
						}(
							obj.IsHidden) + ","
					ret += "\"" + "isOpenable" + "\"" + ":" +
						func(currObj bool) string {
							return fmt.Sprintf("%t", currObj)
						}(
							obj.IsOpenable) + ","
					ret += "\"" + "isUninstallable" + "\"" + ":" +
						func(currObj bool) string {
							return fmt.Sprintf("%t", currObj)
						}(
							obj.IsUninstallable) + ","
					ret += "\"" + "clearData" + "\"" + ":" +
						func(currObj bool) string {
							return fmt.Sprintf("%t", currObj)
						}(
							obj.ClearData) + ","
					ret += "\"" + "reboot" + "\"" + ":" +
						func(currObj bool) string {
							return fmt.Sprintf("%t", currObj)
						}(
							obj.Reboot) + ","
					ret += "\"" + "package" + "\"" + ":" +
						func(currObj string) string {

							return "\"" + strings.Replace(strings.Replace(strings.Replace(strings.Replace(strings.Replace(strings.Replace(currObj, "\"", "\\\"", -1), "\n", "\\n", -1), "\r", "\\r", -1), "\t", "\\t", -1), "", "", -1), "'", "\\\\'", -1) + "\""
						}(
							obj.Package) + ","
					ret += "\"" + "action" + "\"" + ":" +
						func(currObj string) string {

							return "\"" + strings.Replace(strings.Replace(strings.Replace(strings.Replace(strings.Replace(strings.Replace(currObj, "\"", "\\\"", -1), "\n", "\\n", -1), "\r", "\\r", -1), "\t", "\\t", -1), "", "", -1), "'", "\\\\'", -1) + "\""
						}(
							obj.Action) + ","
					ret += "\"" + "versionCode" + "\"" + ":" +
						func(currObj string) string {

							return "\"" + strings.Replace(strings.Replace(strings.Replace(strings.Replace(strings.Replace(strings.Replace(currObj, "\"", "\\\"", -1), "\n", "\\n", -1), "\r", "\\r", -1), "\t", "\\t", -1), "", "", -1), "'", "\\\\'", -1) + "\""
						}(
							obj.VersionCode) + ","
					ret += "\"" + "isBlocked" + "\"" + ":" +
						func(currObj bool) string {
							return fmt.Sprintf("%t", currObj)
						}(
							obj.IsBlocked) + ","
					ret += "\"" + "isLatest" + "\"" + ":" +
						func(currObj bool) string {
							return fmt.Sprintf("%t", currObj)
						}(
							obj.IsLatest) + ","
					ret += "\"" + "uninstallFirst" + "\"" + ":" +
						func(currObj bool) string {
							return fmt.Sprintf("%t", currObj)
						}(
							obj.UninstallFirst) + ","
					ret = string(ret[:len(ret)-1]) + "}"
					return ret
				}(el) + ","
			}
			if ret != "" {
				ret = ret[:len(ret)-1]
			}
			ret += "]"
			return ret
		}(obj.Configuration) + ","
		ret += "\"" + "description" + "\"" + ":" +
			func(currObj string) string {

				return "\"" + strings.Replace(strings.Replace(strings.Replace(strings.Replace(strings.Replace(strings.Replace(currObj, "\"", "\\\"", -1), "\n", "\\n", -1), "\r", "\\r", -1), "\t", "\\t", -1), "", "", -1), "'", "\\\\'", -1) + "\""
			}(
				obj.Description) + ","
		ret += "\"" + "isEnabled" + "\"" + ":" +
			func(currObj bool) string {
				return fmt.Sprintf("%t", currObj)
			}(
				obj.IsEnabled) + ","
		ret += "\"" + "__v" + "\"" + ":" +
			func(currObj int) string {
				return fmt.Sprintf("%d", currObj)
			}(
				obj.Version) + ","
		ret = string(ret[:len(ret)-1]) + "}"
		return ret
	}(obj)
}
