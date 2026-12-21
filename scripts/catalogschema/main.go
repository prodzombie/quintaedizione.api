package main

import (
	"encoding/json"
	"os"
	"strings"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/catalog/v2"
	"google.golang.org/protobuf/reflect/protoreflect"
)

type object = map[string]any

var schemas = object{}

func ref(d protoreflect.MessageDescriptor) object {
	name := string(d.FullName())
	if name == "google.protobuf.Struct" {
		return object{"type": "object", "additionalProperties": true}
	}
	name = strings.TrimPrefix(name, "catalog.v2.")
	if _, ok := schemas[name]; !ok {
		props := object{}
		schema := object{"type": "object", "properties": props}
		schemas[name] = schema
		fields := d.Fields()
		for i := 0; i < fields.Len(); i++ {
			f := fields.Get(i)
			var v object
			if f.IsMap() {
				v = object{"type": "object", "additionalProperties": scalar(f.MapValue())}
			} else {
				v = scalar(f)
				if f.IsList() {
					v = object{"type": "array", "items": v}
				}
			}
			props[string(f.Name())] = v
		}
		for i := 0; i < d.Oneofs().Len(); i++ {
			o := d.Oneofs().Get(i)
			if o.IsSynthetic() {
				continue
			}
			alternatives := []any{}
			for i := 0; i < o.Fields().Len(); i++ {
				alternatives = append(alternatives, object{"required": []string{string(o.Fields().Get(i).Name())}})
			}
			absent := object{"not": object{"anyOf": alternatives}}
			oneOf := object{"oneOf": append(alternatives, absent)}
			constraints, _ := schema["allOf"].([]any)
			schema["allOf"] = append(constraints, oneOf)
		}
	}
	return object{"$ref": "#/components/schemas/" + name}
}

func scalar(f protoreflect.FieldDescriptor) object {
	switch f.Kind() {
	case protoreflect.MessageKind:
		return ref(f.Message())
	case protoreflect.BoolKind:
		return object{"type": "boolean"}
	case protoreflect.StringKind:
		return object{"type": "string"}
	case protoreflect.DoubleKind:
		return object{"type": "number", "format": "double"}
	case protoreflect.Int64Kind:
		return object{"type": "string", "pattern": "^-?[0-9]+$"}
	case protoreflect.Int32Kind:
		return object{"type": "integer", "format": "int32"}
	default:
		panic(f.FullName())
	}
}

func main() {
	file := "api/openapi/v2/openapi.yaml"
	raw, e := os.ReadFile(file)
	if e != nil {
		panic(e)
	}
	var doc object
	if e = json.Unmarshal(raw, &doc); e != nil {
		panic(e)
	}
	components := doc["components"].(object)
	schemas["Error"] = components["schemas"].(object)["Error"]
	service := pb.File_catalog_v2_catalog_proto.Services().Get(0)
	for i := 0; i < service.Methods().Len(); i++ {
		method := service.Methods().Get(i)
		ref(method.Input())
		ref(method.Output())
	}
	components["schemas"] = schemas
	raw, e = json.MarshalIndent(doc, "", "  ")
	if e != nil {
		panic(e)
	}
	if e = os.WriteFile(file, append(raw, '\n'), 0644); e != nil {
		panic(e)
	}
}
