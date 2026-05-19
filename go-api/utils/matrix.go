package utils

import "gonum.org/v1/gonum/mat"

func MatrixToSlice(m mat.Matrix) [][]float64 {
	r, c := m.Dims()
	result := make([][]float64, r)

	for i := 0; i < r; i++ {
		result[i] = make([]float64, c)
		for j := 0; j < c; j++ {
			result[i][j] = m.At(i, j)
		}
	}

	return result
}
