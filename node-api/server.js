const express = require('express');
const app = express();

app.use(express.json());

//Endpoint para recibir las matrices
app.post('/api/stats', (req, res) => {

    const { qMatrix, rMatrix } = req.body;

    const allNumbers = [...qMatrix.flat(), ...rMatrix.flat()];

    //Obtenemos el máximo, mínimo, suma y promedio de los números en ambas matrices
    const max = Math.max(...allNumbers);
    const min = Math.min(...allNumbers);
    const sum = allNumbers.reduce((a, b) => a + b, 0);

    const avg = sum / allNumbers.length;

    // funcion para verificar si una matriz es diagonal
    function isDiagonal(matrix) {
        for (let i = 0; i < matrix.length; i++) {
            for (let j = 0; j < matrix[i].length; j++) {
                if (i !== j && matrix[i][j] !== 0) {
                    return false;
                }
            }
        }

        return true;
    }

    // Verificamos si las matrices Q y R son diagonales
    const isQDiagonal = isDiagonal(qMatrix);
    const isRDiagonal = isDiagonal(rMatrix);

    res.json({
        max,
        min,
        sum,
        avg,
        isQDiagonal,
        isRDiagonal
    });

});

app.listen(process.env.PORT || 3001, () => {
    console.log('Servidor escuchando en el puerto 3001');
});