package ingestion

import (
	"encoding/json"
	"testing"

	"github.com/PaesslerAG/jsonpath"
)

func TestConvertToInt64(t *testing.T) {
	tests := []struct {
		name    string
		v       interface{}
		want    int64
		wantErr bool
	}{
		{"int64", int64(42), 42, false},
		{"int", int(42), 42, false},
		{"int8", int8(42), 42, false},
		{"int16", int16(42), 42, false},
		{"int32", int32(42), 42, false},
		{"uint", uint(42), 42, false},
		{"uint8", uint8(42), 42, false},
		{"uint16", uint16(42), 42, false},
		{"uint32", uint32(42), 42, false},
		{"uint64", uint64(42), 42, false},
		{"float32", float32(42.7), 42, false},
		{"float64", float64(42.7), 42, false},
		{"string_ok", "123", 123, false},
		{"string_bad", "abc", 0, true},
		{"nil_like", []int{}, 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := convertToInt64(tt.v)
			if (err != nil) != tt.wantErr {
				t.Errorf("convertToInt64() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("convertToInt64() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestConvertToFloat64(t *testing.T) {
	tests := []struct {
		name    string
		v       interface{}
		want    float64
		wantErr bool
	}{
		{"float64", float64(25.5), 25.5, false},
		{"float32", float32(25.5), 25.5, false},
		{"int", int(25), 25, false},
		{"int8", int8(25), 25, false},
		{"int64", int64(25), 25, false},
		{"uint", uint(25), 25, false},
		{"uint64", uint64(25), 25, false},
		{"string_ok", "25.5", 25.5, false},
		{"string_bad", "x", 0, true},
		{"slice", []int{1}, 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := convertToFloat64(tt.v)
			if (err != nil) != tt.wantErr {
				t.Errorf("convertToFloat64() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("convertToFloat64() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestConvertToBool(t *testing.T) {
	tests := []struct {
		name    string
		v       interface{}
		want    bool
		wantErr bool
	}{
		{"bool_true", true, true, false},
		{"bool_false", false, false, false},
		{"int_1", int(1), true, false},
		{"int_0", int(0), false, false},
		{"int8_1", int8(1), true, false},
		{"float_nonzero", float64(0.1), true, false},
		{"string_true", "true", true, false},
		{"string_false", "false", false, false},
		{"string_bad", "x", false, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := convertToBool(tt.v)
			if (err != nil) != tt.wantErr {
				t.Errorf("convertToBool() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("convertToBool() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestConvertToString(t *testing.T) {
	tests := []struct {
		name string
		v    interface{}
		want string
	}{
		{"string", "hello", "hello"},
		{"int", 42, "42"},
		{"float", 25.5, "25.5"},
		{"bool", true, "true"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := convertToString(tt.v)
			if err != nil {
				t.Errorf("convertToString() unexpected error %v", err)
				return
			}
			if got != tt.want {
				t.Errorf("convertToString() = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestJsonPathCompatibility 测试 JSONPath 是否支持不带 $ 的写法
func TestJsonPathCompatibility(t *testing.T) {
	// 测试用的 JSON 数据
	jsonStr := `{
		"values": {
			"temp": 25.5,
			"hum": 60.0
		},
		"device": {
			"id": "sensor001",
			"status": "active"
		}
	}`

	var jsonData interface{}
	if err := json.Unmarshal([]byte(jsonStr), &jsonData); err != nil {
		t.Fatalf("Failed to unmarshal JSON: %v", err)
	}

	tests := []struct {
		name     string
		jsonPath string
		want     interface{}
		wantErr  bool
	}{
		{
			name:     "标准格式带$",
			jsonPath: "$.values.temp",
			want:     25.5,
			wantErr:  false,
		},
		{
			name:     "兼容格式不带$",
			jsonPath: "values.temp",
			want:     25.5,
			wantErr:  false,
		},
		{
			name:     "标准格式嵌套",
			jsonPath: "$.device.id",
			want:     "sensor001",
			wantErr:  false,
		},
		{
			name:     "兼容格式嵌套",
			jsonPath: "device.id",
			want:     "sensor001",
			wantErr:  false,
		},
		{
			name:     "标准格式深层嵌套",
			jsonPath: "$.values.hum",
			want:     60.0,
			wantErr:  false,
		},
		{
			name:     "兼容格式深层嵌套",
			jsonPath: "values.hum",
			want:     60.0,
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			value, err := jsonpath.Get(tt.jsonPath, jsonData)
			if (err != nil) != tt.wantErr {
				t.Errorf("jsonpath.Get(%q) error = %v, wantErr %v", tt.jsonPath, err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if value != tt.want {
					t.Errorf("jsonpath.Get(%q) = %v, want %v", tt.jsonPath, value, tt.want)
				}
			}
		})
	}
}
