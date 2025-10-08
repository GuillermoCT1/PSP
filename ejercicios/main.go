package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Producto struct {
	ID        string
	Nombre    string
	Categoria string
	Precio    float64
	Stock     int
}

type Transaccion struct {
	Tipo       string
	IDProducto string
	Cantidad   int
	Fecha      string
}

// Leer archivo de inventario
func leerInventario(nombreArchivo string) ([]Producto, error) {
	file, err := os.Open(nombreArchivo)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.Comma = ','

	_, _ = reader.Read() // saltar encabezado
	var productos []Producto

	for {
		linea, err := reader.Read()
		if err != nil {
			break
		}

		precio, _ := strconv.ParseFloat(linea[3], 64)
		stock, _ := strconv.Atoi(linea[4])

		productos = append(productos, Producto{
			ID:        linea[0],
			Nombre:    linea[1],
			Categoria: linea[2],
			Precio:    precio,
			Stock:     stock,
		})
	}

	return productos, nil
}

// Leer archivo de transacciones
func leerTransacciones(nombreArchivo string) ([]Transaccion, error) {
	file, err := os.Open(nombreArchivo)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.Comma = ','

	_, _ = reader.Read() // saltar encabezado
	var transacciones []Transaccion

	for {
		linea, err := reader.Read()
		if err != nil {
			break
		}

		cantidad, _ := strconv.Atoi(linea[2])

		transacciones = append(transacciones, Transaccion{
			Tipo:       strings.ToUpper(linea[0]),
			IDProducto: linea[1],
			Cantidad:   cantidad,
			Fecha:      linea[3],
		})
	}

	return transacciones, nil
}

// Procesar transacciones y registrar errores
func procesarTransacciones(productos []Producto, transacciones []Transaccion) []string {
	errores := []string{}

	// Mapa para acceso rápido a productos
	inventario := make(map[string]*Producto)
	for i := range productos {
		inventario[productos[i].ID] = &productos[i]
	}

	for _, t := range transacciones {
		producto, existe := inventario[t.IDProducto]
		if !existe {
			errores = append(errores, logError(fmt.Sprintf("Producto %s no encontrado en transacción de tipo %s", t.IDProducto, t.Tipo)))
			continue
		}

		switch t.Tipo {
		case "VENTA":
			if producto.Stock < t.Cantidad {
				errores = append(errores, logError(fmt.Sprintf("Stock insuficiente para venta. Producto: %s, Stock actual: %d, Cantidad solicitada: %d", t.IDProducto, producto.Stock, t.Cantidad)))
			} else {
				producto.Stock -= t.Cantidad
			}
		case "COMPRA", "DEVOLUCION":
			producto.Stock += t.Cantidad
		default:
			errores = append(errores, logError(fmt.Sprintf("Tipo de transacción desconocido: %s", t.Tipo)))
		}
	}

	return errores
}

// Generar string con formato de error
func logError(msg string) string {
	now := time.Now().Format("2006-01-02 15:04:05")
	return fmt.Sprintf("[%s] ERROR: %s", now, msg)
}

// Escribir inventario actualizado
func escribirInventario(productos []Producto, nombreArchivo string) error {
	file, err := os.Create(nombreArchivo)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	writer.Write([]string{"ID", "Nombre", "Categoría", "Precio", "Stock"})

	for _, p := range productos {
		writer.Write([]string{
			p.ID,
			p.Nombre,
			p.Categoria,
			fmt.Sprintf("%.2f", p.Precio),
			strconv.Itoa(p.Stock),
		})
	}

	writer.Flush()
	return nil
}

// Reporte de productos con bajo stock
func generarReporteBajoStock(productos []Producto, limite int) error {
	file, err := os.Create("productos_bajo_stock.txt")
	if err != nil {
		return err
	}
	defer file.Close()

	file.WriteString("ALERTA: PRODUCTOS CON BAJO STOCK\n")
	file.WriteString("================================\n")
	total := 0
	for _, p := range productos {
		if p.Stock < limite {
			file.WriteString(fmt.Sprintf("ID: %s | %s | Stock actual: %d unidades\n", p.ID, p.Nombre, p.Stock))
			total++
		}
	}
	file.WriteString(fmt.Sprintf("Total de productos con bajo stock: %d\n", total))
	return nil
}

// Escribir log de errores
func escribirLog(errores []string, nombreArchivo string) error {
	file, err := os.Create(nombreArchivo)
	if err != nil {
		return err
	}
	defer file.Close()

	for _, errStr := range errores {
		file.WriteString(errStr + "\n")
	}
	return nil
}

// Función principal
func main() {
	productos, err := leerInventario("inventario.txt")
	if err != nil {
		fmt.Println("Error leyendo inventario:", err)
		return
	}

	transacciones, err := leerTransacciones("transacciones.txt")
	if err != nil {
		fmt.Println("Error leyendo transacciones:", err)
		return
	}

	errores := procesarTransacciones(productos, transacciones)

	// Escritura de resultados
	escribirInventario(productos, "inventario_actualizado.txt")
	generarReporteBajoStock(productos, 10)
	escribirLog(errores, "errores.log")

	fmt.Println("Procesamiento completado.")
}
