package starrs

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/Notifiarr/toolbarr/pkg/mnd"
	wr "github.com/wailsapp/wails/v2/pkg/runtime"
)

// decodeConfig copies a Wails payload or typed Starr struct into dest.
func decodeConfig(src, dest any) error {
	if src == nil {
		return errors.New("missing config payload")
	}

	encoded, err := json.Marshal(src)
	if err != nil {
		return fmt.Errorf("encoding config payload: %w", err)
	}

	if err := json.Unmarshal(encoded, dest); err != nil {
		return fmt.Errorf("decoding config payload: %w", err)
	}

	return nil
}

// structMap copies exported JSON fields, including zero values omitted by omitempty.
func structMap(value any) map[string]any {
	if value == nil {
		return map[string]any{}
	}

	valueOf := reflect.ValueOf(value)
	for valueOf.Kind() == reflect.Pointer {
		if valueOf.IsNil() {
			return map[string]any{}
		}

		valueOf = valueOf.Elem()
	}

	if valueOf.Kind() != reflect.Struct {
		return map[string]any{}
	}

	out := make(map[string]any, valueOf.NumField())
	valueType := valueOf.Type()

	for idx := range valueOf.NumField() {
		field := valueType.Field(idx)
		if field.PkgPath != "" {
			continue
		}

		name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		if name == "" || name == "-" {
			continue
		}

		out[name] = valueOf.Field(idx).Interface()
	}

	return out
}

// exportConfig saves one Starr config object to a JSON file.
func (s *Starrs) exportConfig(item string, config *AppConfig, data any, err error) (string, error) {
	if err != nil {
		wr.LogError(s.ctx, err.Error())
		return "", errors.New(s.log.Translate("Getting %s from %s: %v", item, config.Name, err))
	}

	filePath, err := wr.SaveFileDialog(s.ctx, wr.SaveDialogOptions{
		DefaultDirectory:           lastPickedDir,
		DefaultFilename:            fmt.Sprintf("%s%s.json", config.App, item),
		Title:                      s.log.Translate("Save %s %s", config.App, item),
		ShowHiddenFiles:            false,
		CanCreateDirectories:       true,
		TreatPackagesAsDirectories: false,
	})
	if err != nil {
		wr.LogError(s.ctx, err.Error())
		return "", errors.New(s.log.Translate("Opening file browser: %v", err))
	} else if filePath == "" {
		return "", nil
	}

	lastPickedDir = filepath.Dir(filePath)

	fileOpen, err := os.OpenFile(filePath, os.O_CREATE|os.O_RDWR|os.O_TRUNC, mnd.Mode0640)
	if err != nil {
		wr.LogError(s.ctx, err.Error())
		return "", errors.New(s.log.Translate("Opening file: %v", err))
	}
	defer fileOpen.Close()

	encoder := json.NewEncoder(fileOpen)
	encoder.SetIndent("", "  ")

	if err = encoder.Encode(data); err != nil {
		wr.LogError(s.ctx, err.Error())
		return "", errors.New(s.log.Translate("Encoding and writing file: %v", err))
	}

	return s.log.Translate("Saved %s to %s", item, filePath), nil
}

// importConfig reads one Starr config object from a JSON file.
func importConfig[N any](s *Starrs, item string, config *AppConfig, input N) (*DataReply, error) { //nolint:varnamelen
	s.log.Tracef("Call:Import%s%s()", config.App, item)

	filePath, err := wr.OpenFileDialog(s.ctx, wr.OpenDialogOptions{
		DefaultDirectory: lastPickedDir,
		DefaultFilename:  fmt.Sprintf("%s%s.json", config.App, item),
		Title:            s.log.Translate("Select Export File"),
		Filters:          []wr.FileFilter{{DisplayName: "JSON (*.json)", Pattern: "*.json"}},
	})
	if err != nil {
		wr.LogError(s.ctx, err.Error())
		return nil, errors.New(s.log.Translate("Opening file browser: %v", err))
	} else if filePath == "" {
		return &DataReply{Msg: ""}, nil
	}

	lastPickedDir = filepath.Dir(filePath)

	fileOpen, err := os.Open(filePath)
	if err != nil {
		wr.LogError(s.ctx, err.Error())
		return nil, errors.New(s.log.Translate("Opening file: %v", err))
	}
	defer fileOpen.Close()

	raw, err := io.ReadAll(fileOpen)
	if err != nil {
		wr.LogError(s.ctx, err.Error())
		return nil, errors.New(s.log.Translate("Opening file: %v", err))
	}

	fields, err := parseImportedConfig(raw, input)
	if err != nil {
		wr.LogError(s.ctx, err.Error())
		return nil, errors.New(s.log.Translate("Decoding input file failed: %v", err))
	}

	return &DataReply{
		Msg:  fmt.Sprintf("Loaded %s from backup file: %s", item, filePath),
		Data: fields,
	}, nil
}

// parseImportedConfig keeps only recognized fields that are present in the file.
func parseImportedConfig[N any](raw []byte, proto N) (map[string]any, error) {
	var decoded any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return nil, err
	}

	obj, ok := decoded.(map[string]any)
	if !ok {
		return nil, errors.New("import file must be a JSON object")
	}

	allowed := structMap(proto)
	fields := make(map[string]any, len(obj))

	for key, value := range obj {
		if _, known := allowed[key]; !known {
			continue
		}

		if value == nil {
			return nil, fmt.Errorf("import field %s is null", key)
		}

		fields[key] = value
	}

	if len(fields) == 0 {
		return nil, errors.New("import file has no recognized fields")
	}

	typed := proto
	if err := decodeConfig(fields, &typed); err != nil {
		return nil, err
	}

	return fields, nil
}
