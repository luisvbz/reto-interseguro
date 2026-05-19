package services

import (
	"encoding/json"

	"github.com/gofiber/fiber/v2"
	"gonum.org/v1/gonum/mat"
	"got-api/config"
	"got-api/utils"
)

type MatrixRequest struct {
	Matrix [][]float64 `json:"matrix"`
}

func ProcessQRDecomposition(req MatrixRequest) (map[string]interface{}, error) {
	if len(req.Matrix) == 0 {
		return nil, fiber.NewError(fiber.StatusBadRequest, "Matrix cannot be empty")
	}

	rows := len(req.Matrix)
	cols := len(req.Matrix[0])

	data := []float64{}
	for _, row := range req.Matrix {
		data = append(data, row...)
	}

	A := mat.NewDense(rows, cols, data)

	var qr mat.QR
	qr.Factorize(A)

	var Q mat.Dense
	var R mat.Dense

	qr.QTo(&Q)
	qr.RTo(&R)

	response := map[string]interface{}{
		"qMatrix": utils.MatrixToSlice(&Q),
		"rMatrix": utils.MatrixToSlice(&R),
	}

	jsonData, err := json.Marshal(response)
	if err != nil {
		return nil, err
	}

	_, resp, errs := fiber.Post(config.AppConfig.NodeAPIURL+"/api/stats").
		Body(jsonData).
		ContentType("application/json").
		Bytes()

	if len(errs) > 0 {
		return nil, errs[0]
	}

	var statsMap map[string]interface{}
	if err := json.Unmarshal(resp, &statsMap); err != nil {
		return nil, err
	}

	finalResponse := map[string]interface{}{
		"qMatrix": response["qMatrix"],
		"rMatrix": response["rMatrix"],
		"stats":   statsMap,
	}

	return finalResponse, nil
}
