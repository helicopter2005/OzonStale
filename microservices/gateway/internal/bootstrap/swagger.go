package bootstrap

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
)

type swaggerOperation map[string]any

type swaggerSpec struct {
	Swagger     string                                 `json:"swagger"`
	Info        map[string]string                      `json:"info"`
	Tags        []map[string]any                       `json:"tags"`
	Consumes    []string                               `json:"consumes"`
	Produces    []string                               `json:"produces"`
	Paths       map[string]map[string]swaggerOperation `json:"paths"`
	Definitions map[string]any                         `json:"definitions"`
}

func buildSwagger(paths []string) ([]byte, error) {
	if len(paths) == 0 {
		return nil, fmt.Errorf("не заданы пути к Swagger")
	}
	spec := swaggerSpec{
		Swagger:     "2.0",
		Info:        map[string]string{"title": "OzonStale API", "version": "v1"},
		Consumes:    []string{"application/json"},
		Produces:    []string{"application/json"},
		Paths:       make(map[string]map[string]swaggerOperation),
		Definitions: make(map[string]any),
	}
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		var part swaggerSpec
		if err := json.Unmarshal(data, &part); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		if part.Swagger != "2.0" || len(part.Paths) == 0 {
			return nil, fmt.Errorf("неверное описание Swagger: %s", path)
		}
		spec.Tags = append(spec.Tags, part.Tags...)
		for name, def := range part.Definitions {
			// Оба сервиса используют общие схемы ошибок gRPC.
			if previous, ok := spec.Definitions[name]; ok && !reflect.DeepEqual(previous, def) {
				return nil, fmt.Errorf("разные схемы Swagger с именем %s", name)
			}
			spec.Definitions[name] = def
		}
		for route, methods := range part.Paths {
			if spec.Paths[route] == nil {
				spec.Paths[route] = make(map[string]swaggerOperation)
			}
			for method, op := range methods {
				if _, exists := spec.Paths[route][method]; exists {
					return nil, fmt.Errorf("повтор маршрута Swagger: %s %s", method, route)
				}
				addSwaggerHeaders(op)
				spec.Paths[route][method] = op
			}
		}
	}
	return json.Marshal(spec)
}

func addSwaggerHeaders(op swaggerOperation) {
	params, _ := op["parameters"].([]any)
	add := func(name, description string, required bool) {
		params = append(params, map[string]any{"name": name, "in": "header", "type": "string", "required": required, "description": description})
	}
	switch op["operationId"] {
	case "DispatchService_GetCurrentDelivery", "DispatchService_Deliver":
		add("X-Courier-ID", "UUID курьера из GET /couriers", true)
	case "OrderService_CreateOrder", "OrderService_GetOrder", "OrderService_ListOrders":
		add("X-User-ID", "Идентификатор покупателя, например user-123.", true)
	}
	if op["operationId"] == "OrderService_CreateOrder" {
		add("Idempotency-Key", "Для нового заказа укажите новый ключ. При повторе того же запроса используйте прежний ключ.", true)
	}
	add("X-Request-ID", "Идентификатор запроса для трассировки.", false)
	op["parameters"] = params
}
