# Módulo 8: Generación de PDF y Excel

## Introducción

La generación de documentos es una necesidad común en aplicaciones empresariales. Este módulo cubre las principales bibliotecas y técnicas para generar PDFs y archivos Excel en Go.

## Generación de PDF

### Bibliotecas Principales

1. **gofpdf**: Puro Go, inspirado en FPDF
2. **unipdf**: Comercial, muy completa
3. **wkhtmltopdf**: Wrapper de wkhtmltopdf

### Usando gofpdf

```go
import (
    "github.com/jung-kurt/gofpdf"
)

func GenerateBasicPDF() error {
    // Crear nuevo PDF
    pdf := gofpdf.New("P", "mm", "A4", "")
    
    // Agregar página
    pdf.AddPage()
    
    // Configurar fuente
    pdf.SetFont("Arial", "B", 16)
    
    // Agregar texto
    pdf.Cell(40, 10, "Hola Mundo")
    
    // Guardar archivo
    return pdf.OutputFileAndClose("output.pdf")
}
```

### PDF Avanzado con gofpdf

```go
type PDFGenerator struct {
    pdf *gofpdf.Fpdf
}

func NewPDFGenerator() *PDFGenerator {
    pdf := gofpdf.New("P", "mm", "A4", "")
    
    // Configurar metadata
    pdf.SetTitle("Reporte Mensual", true)
    pdf.SetAuthor("Sistema XYZ", true)
    pdf.SetSubject("Reporte de Ventas", true)
    
    return &PDFGenerator{pdf: pdf}
}

// Header personalizado
func (g *PDFGenerator) Header() {
    g.pdf.SetHeaderFunc(func() {
        // Logo
        g.pdf.Image("logo.png", 10, 6, 30, 0, false, "", 0, "")
        
        // Título
        g.pdf.SetFont("Arial", "B", 15)
        g.pdf.Cell(80, 0, "")
        g.pdf.Cell(30, 10, "Reporte de Ventas", "", 0, "C")
        
        // Fecha
        g.pdf.SetFont("Arial", "", 12)
        g.pdf.Cell(50, 10, time.Now().Format("02/01/2006"), "", 0, "R")
        
        g.pdf.Ln(20)
    })
}

// Footer personalizado
func (g *PDFGenerator) Footer() {
    g.pdf.SetFooterFunc(func() {
        g.pdf.SetY(-15)
        g.pdf.SetFont("Arial", "I", 8)
        g.pdf.Cell(0, 10, fmt.Sprintf("Página %d", g.pdf.PageNo()), "", 0, "C")
    })
}

// Tabla de datos
func (g *PDFGenerator) AddTable(headers []string, data [][]string) {
    // Configurar colores y fuente
    g.pdf.SetFillColor(224, 235, 255)
    g.pdf.SetTextColor(0, 0, 0)
    g.pdf.SetDrawColor(128, 0, 0)
    g.pdf.SetLineWidth(0.3)
    g.pdf.SetFont("Arial", "", 12)
    
    // Calcular ancho de columnas
    pageWidth, _ := g.pdf.GetPageSize()
    margin := 10.0
    tableWidth := pageWidth - 2*margin
    colWidth := tableWidth / float64(len(headers))
    
    // Headers
    g.pdf.SetFont("Arial", "B", 12)
    for _, header := range headers {
        g.pdf.CellFormat(colWidth, 7, header, "1", 0, "C", true, 0, "")
    }
    g.pdf.Ln(-1)
    
    // Datos
    g.pdf.SetFont("Arial", "", 10)
    fill := false
    for _, row := range data {
        for _, col := range row {
            g.pdf.CellFormat(colWidth, 6, col, "LR", 0, "L", fill, 0, "")
        }
        g.pdf.Ln(-1)
        fill = !fill // Alternar color de fondo
    }
    
    // Línea de cierre
    g.pdf.Cell(tableWidth, 0, "", "T", 0, "", false, 0, "")
}

// Gráficos
func (g *PDFGenerator) AddChart(chartType string, data map[string]float64) {
    switch chartType {
    case "pie":
        g.addPieChart(data)
    case "bar":
        g.addBarChart(data)
    }
}

func (g *PDFGenerator) addPieChart(data map[string]float64) {
    // Calcular total
    total := 0.0
    for _, v := range data {
        total += v
    }
    
    // Configurar posición y tamaño
    x, y := 80.0, 60.0
    radius := 30.0
    
    // Dibujar sectores
    angle := 0.0
    colors := [][]int{{255, 0, 0}, {0, 255, 0}, {0, 0, 255}, {255, 255, 0}}
    i := 0
    
    for label, value := range data {
        percentage := value / total
        endAngle := angle + percentage*360
        
        // Color
        color := colors[i%len(colors)]
        g.pdf.SetFillColor(color[0], color[1], color[2])
        
        // Dibujar sector
        g.pdf.Sector(x, y, radius, radius, angle, endAngle, "F")
        
        // Label
        labelAngle := (angle + endAngle) / 2
        labelX := x + radius*1.3*math.Cos(labelAngle*math.Pi/180)
        labelY := y + radius*1.3*math.Sin(labelAngle*math.Pi/180)
        
        g.pdf.SetFont("Arial", "", 8)
        g.pdf.Text(labelX, labelY, fmt.Sprintf("%s (%.1f%%)", 
            label, percentage*100))
        
        angle = endAngle
        i++
    }
}
```

### Generación desde HTML

```go
import (
    "github.com/SebastiaanKlippert/go-wkhtmltopdf"
)

func HTMLToPDF(html string, outputPath string) error {
    // Crear generador de PDF
    pdfg, err := wkhtmltopdf.NewPDFGenerator()
    if err != nil {
        return err
    }
    
    // Agregar página desde HTML
    pdfg.AddPage(wkhtmltopdf.NewPageReader(strings.NewReader(html)))
    
    // Opciones
    pdfg.Orientation.Set(wkhtmltopdf.OrientationPortrait)
    pdfg.Dpi.Set(300)
    pdfg.PageSize.Set(wkhtmltopdf.PageSizeA4)
    pdfg.MarginTop.Set(20)
    pdfg.MarginBottom.Set(20)
    
    // Crear PDF
    err = pdfg.Create()
    if err != nil {
        return err
    }
    
    // Escribir a archivo
    return pdfg.WriteFile(outputPath)
}

// Template HTML
func GenerateInvoicePDF(invoice *Invoice) error {
    tmpl := `
    <!DOCTYPE html>
    <html>
    <head>
        <style>
            body { font-family: Arial, sans-serif; }
            .header { background-color: #f0f0f0; padding: 20px; }
            .invoice-details { margin: 20px 0; }
            table { width: 100%; border-collapse: collapse; }
            th, td { padding: 10px; text-align: left; border-bottom: 1px solid #ddd; }
            .total { font-weight: bold; font-size: 18px; }
        </style>
    </head>
    <body>
        <div class="header">
            <h1>Factura #{{.Number}}</h1>
            <p>Fecha: {{.Date}}</p>
        </div>
        
        <div class="invoice-details">
            <h3>Cliente:</h3>
            <p>{{.Customer.Name}}<br>
            {{.Customer.Address}}<br>
            {{.Customer.Email}}</p>
        </div>
        
        <table>
            <thead>
                <tr>
                    <th>Descripción</th>
                    <th>Cantidad</th>
                    <th>Precio</th>
                    <th>Total</th>
                </tr>
            </thead>
            <tbody>
                {{range .Items}}
                <tr>
                    <td>{{.Description}}</td>
                    <td>{{.Quantity}}</td>
                    <td>${{.Price}}</td>
                    <td>${{.Total}}</td>
                </tr>
                {{end}}
            </tbody>
        </table>
        
        <p class="total">Total: ${{.Total}}</p>
    </body>
    </html>
    `
    
    // Parsear template
    t, err := template.New("invoice").Parse(tmpl)
    if err != nil {
        return err
    }
    
    // Generar HTML
    var buf bytes.Buffer
    err = t.Execute(&buf, invoice)
    if err != nil {
        return err
    }
    
    // Convertir a PDF
    return HTMLToPDF(buf.String(), fmt.Sprintf("invoice-%s.pdf", invoice.Number))
}
```

## Generación de Excel

### Biblioteca Excelize

```go
import (
    "github.com/xuri/excelize/v2"
)

func GenerateBasicExcel() error {
    // Crear nuevo archivo
    f := excelize.NewFile()
    
    // Crear hoja
    index := f.NewSheet("Ventas")
    
    // Establecer valores
    f.SetCellValue("Ventas", "A1", "Producto")
    f.SetCellValue("Ventas", "B1", "Cantidad")
    f.SetCellValue("Ventas", "C1", "Precio")
    f.SetCellValue("Ventas", "D1", "Total")
    
    // Agregar datos
    products := [][]interface{}{
        {"Laptop", 10, 999.99, "=B2*C2"},
        {"Mouse", 50, 19.99, "=B3*C3"},
        {"Teclado", 30, 49.99, "=B4*C4"},
    }
    
    for i, product := range products {
        row := i + 2
        f.SetCellValue("Ventas", fmt.Sprintf("A%d", row), product[0])
        f.SetCellValue("Ventas", fmt.Sprintf("B%d", row), product[1])
        f.SetCellValue("Ventas", fmt.Sprintf("C%d", row), product[2])
        f.SetCellFormula("Ventas", fmt.Sprintf("D%d", row), product[3].(string))
    }
    
    // Establecer hoja activa
    f.SetActiveSheet(index)
    
    // Guardar archivo
    return f.SaveAs("ventas.xlsx")
}
```

### Excel Avanzado

```go
type ExcelGenerator struct {
    file *excelize.File
}

func NewExcelGenerator() *ExcelGenerator {
    return &ExcelGenerator{
        file: excelize.NewFile(),
    }
}

// Estilos personalizados
func (e *ExcelGenerator) CreateStyles() (map[string]int, error) {
    styles := make(map[string]int)
    
    // Estilo para headers
    headerStyle, err := e.file.NewStyle(&excelize.Style{
        Font: &excelize.Font{
            Bold:   true,
            Size:   12,
            Color:  "#FFFFFF",
            Family: "Arial",
        },
        Fill: excelize.Fill{
            Type:    "pattern",
            Color:   []string{"#0066CC"},
            Pattern: 1,
        },
        Alignment: &excelize.Alignment{
            Horizontal: "center",
            Vertical:   "center",
        },
        Border: []excelize.Border{
            {Type: "left", Color: "#000000", Style: 1},
            {Type: "right", Color: "#000000", Style: 1},
            {Type: "top", Color: "#000000", Style: 1},
            {Type: "bottom", Color: "#000000", Style: 1},
        },
    })
    if err != nil {
        return nil, err
    }
    styles["header"] = headerStyle
    
    // Estilo para moneda
    currencyStyle, err := e.file.NewStyle(&excelize.Style{
        NumFmt: 4, // $#,##0.00
    })
    if err != nil {
        return nil, err
    }
    styles["currency"] = currencyStyle
    
    // Estilo para porcentaje
    percentStyle, err := e.file.NewStyle(&excelize.Style{
        NumFmt: 10, // 0.00%
    })
    if err != nil {
        return nil, err
    }
    styles["percent"] = percentStyle
    
    return styles, nil
}

// Crear reporte con múltiples hojas
func (e *ExcelGenerator) CreateSalesReport(data *SalesData) error {
    styles, err := e.CreateStyles()
    if err != nil {
        return err
    }
    
    // Hoja 1: Resumen
    e.createSummarySheet(data, styles)
    
    // Hoja 2: Detalle de ventas
    e.createDetailSheet(data, styles)
    
    // Hoja 3: Gráficos
    e.createChartsSheet(data)
    
    return nil
}

func (e *ExcelGenerator) createDetailSheet(data *SalesData, 
    styles map[string]int) error {
    
    sheet := "Detalle"
    e.file.NewSheet(sheet)
    
    // Headers
    headers := []string{"Fecha", "Cliente", "Producto", "Cantidad", 
        "Precio Unitario", "Total", "Descuento", "Total Neto"}
    
    for col, header := range headers {
        cell := fmt.Sprintf("%s1", string('A'+col))
        e.file.SetCellValue(sheet, cell, header)
        e.file.SetCellStyle(sheet, cell, cell, styles["header"])
    }
    
    // Datos
    for i, sale := range data.Sales {
        row := i + 2
        e.file.SetCellValue(sheet, fmt.Sprintf("A%d", row), 
            sale.Date.Format("02/01/2006"))
        e.file.SetCellValue(sheet, fmt.Sprintf("B%d", row), sale.Customer)
        e.file.SetCellValue(sheet, fmt.Sprintf("C%d", row), sale.Product)
        e.file.SetCellValue(sheet, fmt.Sprintf("D%d", row), sale.Quantity)
        
        // Precio con estilo de moneda
        e.file.SetCellValue(sheet, fmt.Sprintf("E%d", row), sale.UnitPrice)
        e.file.SetCellStyle(sheet, fmt.Sprintf("E%d", row), 
            fmt.Sprintf("E%d", row), styles["currency"])
        
        // Fórmulas
        e.file.SetCellFormula(sheet, fmt.Sprintf("F%d", row), 
            fmt.Sprintf("=D%d*E%d", row, row))
        e.file.SetCellStyle(sheet, fmt.Sprintf("F%d", row), 
            fmt.Sprintf("F%d", row), styles["currency"])
        
        // Descuento
        e.file.SetCellValue(sheet, fmt.Sprintf("G%d", row), sale.Discount)
        e.file.SetCellStyle(sheet, fmt.Sprintf("G%d", row), 
            fmt.Sprintf("G%d", row), styles["percent"])
        
        // Total neto
        e.file.SetCellFormula(sheet, fmt.Sprintf("H%d", row), 
            fmt.Sprintf("=F%d*(1-G%d)", row, row))
        e.file.SetCellStyle(sheet, fmt.Sprintf("H%d", row), 
            fmt.Sprintf("H%d", row), styles["currency"])
    }
    
    // Totales
    lastRow := len(data.Sales) + 2
    e.file.SetCellValue(sheet, fmt.Sprintf("C%d", lastRow), "TOTAL")
    e.file.SetCellFormula(sheet, fmt.Sprintf("F%d", lastRow), 
        fmt.Sprintf("=SUM(F2:F%d)", lastRow-1))
    e.file.SetCellFormula(sheet, fmt.Sprintf("H%d", lastRow), 
        fmt.Sprintf("=SUM(H2:H%d)", lastRow-1))
    
    // Auto-ajustar columnas
    cols := []string{"A", "B", "C", "D", "E", "F", "G", "H"}
    for _, col := range cols {
        e.file.SetColWidth(sheet, col, col, 15)
    }
    
    // Agregar filtros
    e.file.AutoFilter(sheet, "A1", fmt.Sprintf("H%d", lastRow-1), "")
    
    // Congelar panel
    e.file.SetPanes(sheet, `{"freeze":true,"split":false,"x_split":0,"y_split":1}`)
    
    return nil
}

// Crear gráficos
func (e *ExcelGenerator) createChartsSheet(data *SalesData) error {
    sheet := "Gráficos"
    e.file.NewSheet(sheet)
    
    // Preparar datos para gráfico
    e.file.SetCellValue(sheet, "A1", "Mes")
    e.file.SetCellValue(sheet, "B1", "Ventas")
    
    for i, month := range data.MonthlySales {
        row := i + 2
        e.file.SetCellValue(sheet, fmt.Sprintf("A%d", row), month.Month)
        e.file.SetCellValue(sheet, fmt.Sprintf("B%d", row), month.Total)
    }
    
    // Crear gráfico de columnas
    chart1 := &excelize.Chart{
        Type: excelize.Col,
        Series: []excelize.ChartSeries{
            {
                Name:       "Ventas Mensuales",
                Categories: fmt.Sprintf("%s!$A$2:$A$%d", sheet, len(data.MonthlySales)+1),
                Values:     fmt.Sprintf("%s!$B$2:$B$%d", sheet, len(data.MonthlySales)+1),
            },
        },
        Title: &excelize.ChartTitle{
            Name: "Ventas por Mes",
        },
        PlotArea: excelize.ChartPlotArea{
            ShowPercent: true,
        },
    }
    
    e.file.AddChart(sheet, "D1", chart1)
    
    // Crear gráfico de pie
    e.file.SetCellValue(sheet, "A15", "Producto")
    e.file.SetCellValue(sheet, "B15", "Ventas")
    
    for i, product := range data.ProductSales {
        row := i + 16
        e.file.SetCellValue(sheet, fmt.Sprintf("A%d", row), product.Name)
        e.file.SetCellValue(sheet, fmt.Sprintf("B%d", row), product.Total)
    }
    
    chart2 := &excelize.Chart{
        Type: excelize.Pie,
        Series: []excelize.ChartSeries{
            {
                Name:       "Ventas por Producto",
                Categories: fmt.Sprintf("%s!$A$16:$A$%d", sheet, 15+len(data.ProductSales)),
                Values:     fmt.Sprintf("%s!$B$16:$B$%d", sheet, 15+len(data.ProductSales)),
            },
        },
        Title: &excelize.ChartTitle{
            Name: "Distribución de Ventas por Producto",
        },
        PlotArea: excelize.ChartPlotArea{
            ShowPercent: true,
        },
    }
    
    e.file.AddChart(sheet, "D15", chart2)
    
    return nil
}

// Validación de datos
func (e *ExcelGenerator) AddDataValidation(sheet string, 
    cellRange string, options []string) error {
    
    dv := excelize.DataValidation{
        Type:         "list",
        Sqref:        cellRange,
        Formula1:     fmt.Sprintf(`"%s"`, strings.Join(options, ",")),
        ShowDropDown: true,
        ShowError:    true,
        ErrorTitle:   "Valor inválido",
        Error:        "Por favor seleccione un valor de la lista",
    }
    
    return e.file.AddDataValidation(sheet, &dv)
}

// Proteger hoja
func (e *ExcelGenerator) ProtectSheet(sheet string, password string) error {
    return e.file.ProtectSheet(sheet, &excelize.FormatSheetProtection{
        Password:      password,
        EditObjects:   false,
        EditScenarios: false,
        SelectLockedCells:   true,
        SelectUnlockedCells: true,
    })
}
```

## Streaming para Archivos Grandes

### Streaming Excel

```go
func GenerateLargeExcel(dataSource DataSource) error {
    file := excelize.NewFile()
    sheet := "LargeData"
    file.NewSheet(sheet)
    
    // Usar StreamWriter para grandes volúmenes
    sw, err := file.NewStreamWriter(sheet)
    if err != nil {
        return err
    }
    
    // Headers
    headers := []interface{}{"ID", "Name", "Email", "Amount", "Date"}
    if err := sw.SetRow("A1", headers); err != nil {
        return err
    }
    
    // Procesar datos en batches
    rowNum := 2
    batch := make([][]interface{}, 0, 1000)
    
    err = dataSource.ForEach(func(record Record) error {
        row := []interface{}{
            record.ID,
            record.Name,
            record.Email,
            record.Amount,
            record.Date.Format("2006-01-02"),
        }
        
        batch = append(batch, row)
        
        // Escribir batch cuando está lleno
        if len(batch) >= 1000 {
            for _, row := range batch {
                cell := fmt.Sprintf("A%d", rowNum)
                if err := sw.SetRow(cell, row); err != nil {
                    return err
                }
                rowNum++
            }
            batch = batch[:0] // Reset batch
        }
        
        return nil
    })
    
    if err != nil {
        return err
    }
    
    // Escribir batch restante
    for _, row := range batch {
        cell := fmt.Sprintf("A%d", rowNum)
        if err := sw.SetRow(cell, row); err != nil {
            return err
        }
        rowNum++
    }
    
    // Flush stream writer
    if err := sw.Flush(); err != nil {
        return err
    }
    
    return file.SaveAs("large_data.xlsx")
}
```

## Templates y Reportes

### Sistema de Templates para PDF

```go
type ReportTemplate interface {
    Generate(data interface{}) (*gofpdf.Fpdf, error)
}

type InvoiceTemplate struct {
    pdf         *gofpdf.Fpdf
    companyInfo CompanyInfo
}

func (t *InvoiceTemplate) Generate(data interface{}) (*gofpdf.Fpdf, error) {
    invoice, ok := data.(*Invoice)
    if !ok {
        return nil, fmt.Errorf("invalid data type")
    }
    
    t.pdf = gofpdf.New("P", "mm", "A4", "")
    t.pdf.AddPage()
    
    // Header con logo y datos de empresa
    t.drawHeader()
    
    // Información del cliente
    t.drawCustomerInfo(invoice.Customer)
    
    // Tabla de items
    t.drawItemsTable(invoice.Items)
    
    // Totales
    t.drawTotals(invoice)
    
    // Footer con términos
    t.drawFooter()
    
    return t.pdf, nil
}

// Template Manager
type TemplateManager struct {
    templates map[string]ReportTemplate
}

func (tm *TemplateManager) GenerateReport(templateName string, 
    data interface{}, output string) error {
    
    template, exists := tm.templates[templateName]
    if !exists {
        return fmt.Errorf("template %s not found", templateName)
    }
    
    pdf, err := template.Generate(data)
    if err != nil {
        return err
    }
    
    return pdf.OutputFileAndClose(output)
}
```

## Performance y Optimización

### Generación Concurrente

```go
func GenerateMultipleReports(reports []ReportRequest, workers int) error {
    var wg sync.WaitGroup
    errors := make(chan error, len(reports))
    semaphore := make(chan struct{}, workers)
    
    for _, req := range reports {
        wg.Add(1)
        go func(r ReportRequest) {
            defer wg.Done()
            
            semaphore <- struct{}{}
            defer func() { <-semaphore }()
            
            var err error
            switch r.Type {
            case "pdf":
                err = generatePDF(r)
            case "excel":
                err = generateExcel(r)
            default:
                err = fmt.Errorf("unknown report type: %s", r.Type)
            }
            
            if err != nil {
                errors <- fmt.Errorf("failed to generate %s: %w", r.Name, err)
            }
        }(req)
    }
    
    wg.Wait()
    close(errors)
    
    // Recolectar errores
    var errs []error
    for err := range errors {
        errs = append(errs, err)
    }
    
    if len(errs) > 0 {
        return fmt.Errorf("report generation errors: %v", errs)
    }
    
    return nil
}

// Cache de templates
type TemplateCache struct {
    cache sync.Map
    ttl   time.Duration
}

type cachedTemplate struct {
    template  ReportTemplate
    createdAt time.Time
}

func (tc *TemplateCache) Get(name string) (ReportTemplate, bool) {
    value, ok := tc.cache.Load(name)
    if !ok {
        return nil, false
    }
    
    cached := value.(*cachedTemplate)
    if time.Since(cached.createdAt) > tc.ttl {
        tc.cache.Delete(name)
        return nil, false
    }
    
    return cached.template, true
}
```