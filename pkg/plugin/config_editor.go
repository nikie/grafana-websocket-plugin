package plugin

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

type settings map[string]string

type customSettings struct {
	jsonData                settings
	decryptedSecureJSONData settings
	headers                 settings
	queryParameters         settings
}

// jsonDataToSettingsMap decodes datasource JSONData into string values. Grafana may add
// non-string fields (booleans, numbers, nested objects); unmarshaling directly into
// map[string]string fails on those versions with:
// "cannot unmarshal ... into Go value of type string"
func jsonDataToSettingsMap(jsonData json.RawMessage) (settings, error) {
	jsonData = bytes.TrimSpace(jsonData)
	if len(jsonData) == 0 || string(jsonData) == "null" {
		return make(settings), nil
	}

	var asMap map[string]interface{}
	if err := json.Unmarshal(jsonData, &asMap); err != nil {
		return nil, fmt.Errorf("error parsing jsonData: %w", err)
	}

	out := make(settings, len(asMap))
	for k, v := range asMap {
		out[k] = jsonValueToString(v)
	}
	return out, nil
}

func jsonValueToString(v interface{}) string {
	if v == nil {
		return ""
	}
	switch t := v.(type) {
	case string:
		return t
	case bool:
		return strconv.FormatBool(t)
	case float64:
		if t == float64(int64(t)) {
			return strconv.FormatInt(int64(t), 10)
		}
		return strconv.FormatFloat(t, 'f', -1, 64)
	case []interface{}:
		b, err := json.Marshal(t)
		if err != nil {
			return fmt.Sprint(t)
		}
		return string(b)
	case map[string]interface{}:
		b, err := json.Marshal(t)
		if err != nil {
			return fmt.Sprint(t)
		}
		return string(b)
	default:
		return fmt.Sprint(t)
	}
}

func NewCustomSettings(jsonData json.RawMessage, decryptedSecureJSONData settings) (*customSettings, error) {
	jsonMap, err := jsonDataToSettingsMap(jsonData)
	if err != nil {
		return nil, err
	}

	customSettings := &customSettings{
		jsonData:                jsonMap,
		decryptedSecureJSONData: decryptedSecureJSONData,
		headers:                 make(settings),
		queryParameters:         make(settings),
	}

	customSettings.getDataSourceCustomSettings()

	return customSettings, nil
}

func (cs *customSettings) getDataSourceCustomSettings() {
	// jsonData has the headers and queryParameters names
	for key, value := range cs.jsonData {
		if strings.HasPrefix(key, "headerName") {
			cs.headers[value] = cs.getCustomSettingValue(key)
		} else if strings.HasPrefix(key, "queryParamName") {
			cs.queryParameters[value] = cs.getCustomSettingValue(key)
		}
	}
}

func (cs *customSettings) getCustomSettingValue(settingName string) string {
	prefixSettingName := ""
	suffixSettingName := ""

	if strings.HasPrefix(settingName, "headerName") || strings.HasPrefix(settingName, "queryParamName") {
		prefixAndSuffix := strings.Split(settingName, "Name")
		prefixSettingName = prefixAndSuffix[0]
		suffixSettingName = prefixAndSuffix[1]
	}

	// decryptedSecureJSONData has the respective values of each header and query parameter name in the jsonData
	settingValue, exists := cs.decryptedSecureJSONData[prefixSettingName+"Value"+suffixSettingName]
	if !exists {
		return "custom setting not found"
	}

	return settingValue
}
