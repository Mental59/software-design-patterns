package main

import "fmt"

type Exporter interface {
	FetchData() string
	FormatData(data string) string
}

type DataMiner struct{}

// Template method: defines the algorithm's execution order.
func (m *DataMiner) ExportData(exporter Exporter) {
	fmt.Println("Starting export...")

	data := exporter.FetchData()
	formattedData := exporter.FormatData(data)
	m.SaveData(formattedData)

	fmt.Println("Export completed!")
}
func (m *DataMiner) SaveData(data string) {
	fmt.Printf("Saving data: %s\n", data)
}

type CSVExporter struct{}

func (e *CSVExporter) FetchData() string {
	fmt.Println("Fetching data for CSV...")
	return "Alice,25\nBob,30"
}
func (e *CSVExporter) FormatData(data string) string {
	fmt.Println("Formatting data as CSV...")
	return data
}

type JSONExporter struct{}

func (e *JSONExporter) FetchData() string {
	fmt.Println("Fetching data for JSON...")
	return "[{\"Alice\":25},{\"Bob\":30}]"
}
func (e *JSONExporter) FormatData(data string) string {
	fmt.Println("Formatting data as JSON...")
	return fmt.Sprintf(`{"users": %s}`, data)
}

func main() {
	csvExporter := CSVExporter{}
	jsonExporter := JSONExporter{}
	dataMiner := DataMiner{}

	dataMiner.ExportData(&csvExporter)
	fmt.Println()
	dataMiner.ExportData(&jsonExporter)
}
