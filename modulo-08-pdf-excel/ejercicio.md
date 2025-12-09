# Ejercicio: Sistema de Reportes Empresariales

## Objetivo
Crear un sistema completo de generación de reportes que permita generar documentos PDF y Excel complejos con datos dinámicos, gráficos, y formatos profesionales.

## Requisitos Funcionales

### 1. Tipos de Reportes
- **Reporte de Ventas**: PDF con gráficos y tablas
- **Estado Financiero**: PDF formal con formato contable
- **Inventario**: Excel con múltiples hojas y fórmulas
- **Factura**: PDF con QR y formato legal
- **Dashboard Ejecutivo**: PDF con KPIs y visualizaciones

### 2. Características de PDF
- Templates reutilizables
- Headers y footers personalizados
- Marcas de agua y logos
- Gráficos (pie, barras, líneas)
- Códigos QR y códigos de barras
- Firmas digitales
- Protección con contraseña

### 3. Características de Excel
- Múltiples hojas relacionadas
- Fórmulas complejas
- Validación de datos
- Formato condicional
- Gráficos dinámicos
- Tablas dinámicas
- Macros básicas

### 4. Funcionalidades del Sistema
- Programación de reportes
- Envío automático por email
- Almacenamiento en cloud
- Historial de generación
- Templates personalizables
- API REST para solicitar reportes
- WebSocket para progreso en tiempo real

## Requisitos Técnicos

### 1. Arquitectura
- Servicio de generación asíncrono
- Cola de trabajos con prioridades
- Cache de templates
- Almacenamiento de reportes generados

### 2. Performance
- Generación concurrente
- Streaming para archivos grandes
- Compresión de archivos
- Optimización de memoria

### 3. Integración
- Base de datos para datos fuente
- S3/Cloud Storage para almacenamiento
- SMTP para envío de emails
- API de terceros para datos externos

## Estructura del Proyecto

```
ejercicio/
├── cmd/
│   ├── api/
│   │   └── main.go
│   └── worker/
│       └── main.go
├── internal/
│   ├── api/
│   │   ├── handlers/
│   │   │   ├── report.go
│   │   │   └── template.go
│   │   └── middleware/
│   │       └── auth.go
│   ├── domain/
│   │   ├── report.go
│   │   ├── template.go
│   │   └── schedule.go
│   ├── service/
│   │   ├── report.go
│   │   ├── pdf.go
│   │   ├── excel.go
│   │   └── notification.go
│   ├── generator/
│   │   ├── pdf/
│   │   │   ├── invoice.go
│   │   │   ├── financial.go
│   │   │   ├── sales.go
│   │   │   └── dashboard.go
│   │   └── excel/
│   │       ├── inventory.go
│   │       ├── analytics.go
│   │       └── budget.go
│   ├── template/
│   │   ├── manager.go
│   │   ├── parser.go
│   │   └── cache.go
│   ├── repository/
│   │   ├── report.go
│   │   └── template.go
│   ├── worker/
│   │   ├── queue.go
│   │   └── processor.go
│   └── storage/
│       └── s3.go
├── pkg/
│   ├── charts/
│   │   ├── pie.go
│   │   ├── bar.go
│   │   └── line.go
│   ├── qrcode/
│   │   └── generator.go
│   └── formatter/
│       ├── currency.go
│       └── date.go
├── templates/
│   ├── pdf/
│   │   ├── invoice.json
│   │   └── report.json
│   └── excel/
│       └── inventory.json
├── assets/
│   ├── fonts/
│   ├── images/
│   └── logos/
├── docker-compose.yml
├── Makefile
└── README.md
```

## Modelos de Dominio

```go
// Report representa un reporte en el sistema
type Report struct {
    ID          string
    Type        ReportType
    Name        string
    Description string
    
    // Configuración
    TemplateID  string
    Format      Format // PDF, Excel, Both
    Parameters  map[string]interface{}
    
    // Scheduling
    Schedule    *Schedule
    
    // Estado
    Status      ReportStatus
    Progress    int
    
    // Resultado
    FileURL     string
    FileSize    int64
    Pages       int
    GeneratedAt *time.Time
    Error       string
    
    // Metadatos
    RequestedBy string
    Tags        []string
    
    // Auditoría
    CreatedAt   time.Time
    UpdatedAt   time.Time
}

// Template define un template reutilizable
type Template struct {
    ID          string
    Name        string
    Type        ReportType
    Format      Format
    
    // Definición
    Layout      json.RawMessage
    Styles      json.RawMessage
    Components  []Component
    
    // Configuración
    PageSetup   PageSetup
    Variables   []Variable
    DataSources []DataSource
    
    // Versioning
    Version     int
    Active      bool
    
    CreatedAt   time.Time
    UpdatedAt   time.Time
}

// Component representa un componente del reporte
type Component struct {
    ID       string
    Type     ComponentType // header, table, chart, text, image
    Position Position
    Config   json.RawMessage
}

// Schedule define la programación de un reporte
type Schedule struct {
    Enabled     bool
    Frequency   string // daily, weekly, monthly
    Time        string // HH:MM
    DayOfWeek   int    // Para weekly
    DayOfMonth  int    // Para monthly
    Recipients  []string
    NextRun     time.Time
}
```

## Generadores Específicos

### Generador de Factura PDF

```go
type InvoiceGenerator struct {
    pdf *gofpdf.Fpdf
    config InvoiceConfig
}

type InvoiceConfig struct {
    Company     CompanyInfo
    Logo        string
    Currency    string
    TaxRate     float64
    ShowQR      bool
    FooterText  string
}

func (g *InvoiceGenerator) Generate(invoice *Invoice) error {
    // Configurar página
    g.setupPage()
    
    // Header con logo
    g.drawHeader()
    
    // Información de factura
    g.drawInvoiceInfo(invoice)
    
    // Información del cliente
    g.drawBillingInfo(invoice.Customer)
    
    // Tabla de items
    g.drawItemsTable(invoice.Items)
    
    // Totales y taxes
    g.drawTotals(invoice)
    
    // Código QR para pago
    if g.config.ShowQR {
        g.drawPaymentQR(invoice)
    }
    
    // Términos y condiciones
    g.drawTerms()
    
    // Footer
    g.drawFooter()
    
    return nil
}
```

### Generador de Dashboard Excel

```go
type DashboardGenerator struct {
    file   *excelize.File
    styles map[string]int
}

func (g *DashboardGenerator) Generate(data *DashboardData) error {
    // Hoja 1: KPIs
    g.createKPISheet(data.KPIs)
    
    // Hoja 2: Ventas
    g.createSalesSheet(data.Sales)
    
    // Hoja 3: Productos
    g.createProductsSheet(data.Products)
    
    // Hoja 4: Análisis
    g.createAnalysisSheet(data)
    
    // Configurar propiedades
    g.setProperties()
    
    return nil
}

func (g *DashboardGenerator) createKPISheet(kpis []KPI) error {
    sheet := "KPIs"
    g.file.NewSheet(sheet)
    
    // Crear cards de KPIs
    row := 2
    col := 2
    
    for i, kpi := range kpis {
        // Card position
        startCell := fmt.Sprintf("%s%d", toChar(col), row)
        endCell := fmt.Sprintf("%s%d", toChar(col+3), row+4)
        
        // Merge cells para card
        g.file.MergeCell(sheet, startCell, endCell)
        
        // Contenido del KPI
        content := fmt.Sprintf("%s\n%v\n%+.1f%%", 
            kpi.Name, kpi.Value, kpi.Change)
        g.file.SetCellValue(sheet, startCell, content)
        
        // Estilo basado en performance
        style := g.getKPIStyle(kpi.Change)
        g.file.SetCellStyle(sheet, startCell, endCell, style)
        
        // Siguiente posición
        col += 5
        if (i+1)%3 == 0 {
            row += 6
            col = 2
        }
    }
    
    return nil
}
```

## API de Reportes

### Endpoints

```
POST   /api/v1/reports/generate
GET    /api/v1/reports
GET    /api/v1/reports/{id}
GET    /api/v1/reports/{id}/download
DELETE /api/v1/reports/{id}
GET    /api/v1/reports/{id}/progress

POST   /api/v1/reports/schedule
GET    /api/v1/reports/schedules
PUT    /api/v1/reports/schedules/{id}
DELETE /api/v1/reports/schedules/{id}

GET    /api/v1/templates
POST   /api/v1/templates
GET    /api/v1/templates/{id}
PUT    /api/v1/templates/{id}
DELETE /api/v1/templates/{id}
POST   /api/v1/templates/{id}/preview
```

### Request/Response

```go
// Generar reporte
type GenerateReportRequest struct {
    Type       string                 `json:"type"`
    TemplateID string                 `json:"template_id"`
    Format     string                 `json:"format"`
    Parameters map[string]interface{} `json:"parameters"`
    Options    ReportOptions         `json:"options"`
}

type ReportOptions struct {
    Async        bool     `json:"async"`
    Email        []string `json:"email"`
    Compress     bool     `json:"compress"`
    Password     string   `json:"password"`
    Watermark    string   `json:"watermark"`
}

// Progress via WebSocket
type ProgressUpdate struct {
    ReportID  string    `json:"report_id"`
    Progress  int       `json:"progress"`
    Status    string    `json:"status"`
    Message   string    `json:"message"`
    Timestamp time.Time `json:"timestamp"`
}
```

## Configuración de Charts

```go
type ChartConfig struct {
    Type       ChartType
    Title      string
    Data       ChartData
    Colors     []string
    ShowLegend bool
    ShowValues bool
    Position   Position
    Size       Size
}

type ChartData struct {
    Labels []string
    Series []Series
}

type Series struct {
    Name   string
    Values []float64
    Color  string
}

// Generador de charts para PDF
func (g *PDFChartGenerator) DrawChart(config ChartConfig) {
    switch config.Type {
    case ChartTypePie:
        g.drawPieChart(config)
    case ChartTypeBar:
        g.drawBarChart(config)
    case ChartTypeLine:
        g.drawLineChart(config)
    }
}
```

## Ejemplo de Uso

```go
// Cliente API
client := NewReportClient("http://localhost:8080", apiKey)

// Generar factura
invoice := &Invoice{
    Number:   "INV-2024-001",
    Date:     time.Now(),
    DueDate:  time.Now().AddDate(0, 0, 30),
    Customer: customer,
    Items:    items,
}

report, err := client.GenerateReport(ctx, &GenerateReportRequest{
    Type:       "invoice",
    Format:     "pdf",
    Parameters: map[string]interface{}{
        "invoice": invoice,
    },
    Options: ReportOptions{
        Email:    []string{"customer@example.com"},
        Password: "secure123",
    },
})

// Seguir progreso
progress := client.SubscribeProgress(report.ID)
for update := range progress {
    fmt.Printf("Progress: %d%% - %s\n", update.Progress, update.Message)
}

// Programar reporte mensual
schedule, err := client.ScheduleReport(ctx, &ScheduleRequest{
    ReportType: "sales_summary",
    TemplateID: "monthly-sales-template",
    Schedule: Schedule{
        Frequency:  "monthly",
        DayOfMonth: 1,
        Time:      "08:00",
        Recipients: []string{"management@example.com"},
    },
    Parameters: map[string]interface{}{
        "include_charts": true,
        "compare_previous": true,
    },
})

// Descargar reporte generado
reader, err := client.DownloadReport(ctx, report.ID)
defer reader.Close()

out, err := os.Create("report.pdf")
defer out.Close()

io.Copy(out, reader)
```

## Puntos Extra

1. **Firma Digital**: Implementar firma digital de PDFs
2. **OCR Integration**: Extraer datos de PDFs escaneados
3. **Multi-idioma**: Soporte para reportes en múltiples idiomas
4. **Exportar a otros formatos**: Word, PowerPoint, CSV
5. **Editor Visual**: Interface para diseñar templates
6. **Webhook Notifications**: Notificar cuando el reporte esté listo
7. **Batch Processing**: Generar múltiples reportes en lote
8. **A/B Testing**: Comparar diferentes versiones de templates