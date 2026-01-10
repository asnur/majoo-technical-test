# Majoo Technical Test - Concurrent CSV Processor

A Go application that processes multiple CSV files concurrently using worker pools and goroutines.

## 📋 Overview

This application demonstrates concurrent processing of CSV files by:
- Reading multiple CSV files simultaneously using worker pools
- Summing numeric values in the first column of each CSV file
- Displaying real-time progress tracking
- Handling errors gracefully

## 🏗️ Architecture

### Components

- **CSVProcessor**: Main processor that coordinates the entire pipeline
- **Worker Pool**: Concurrent workers that process CSV files
- **Progress Tracker**: Real-time progress monitoring using atomic operations
- **Error Handler**: Centralized error logging and handling

### Design Patterns

- **Worker Pool Pattern**: Multiple goroutines process jobs concurrently
- **Producer-Consumer Pattern**: Jobs are produced and consumed via channels
- **Observer Pattern**: Progress tracking monitors results

## 🚀 Getting Started

### Prerequisites

- Go 1.25.5 or later
- CSV files to process (sample files provided)

### Installation

1. Clone the repository:
```bash
git clone https://github.com/asnur/majoo-technical-test.git
cd majoo-technical-test
```

2. Initialize Go modules:
```bash
go mod tidy
```

### Running the Application

```bash
go run main.go
```

## 📁 File Structure

```
majoo-technical-test/
├── main.go          # Main application code
├── go.mod           # Go module definition
├── data1.csv        # Sample CSV file 1
├── data2.csv        # Sample CSV file 2
├── data3.csv        # Sample CSV file 3
└── README.md        # This file
```

## 📊 Sample Data

The application includes three sample CSV files:

### data1.csv
Contains 10 numeric values that sum to **1,765**

### data2.csv  
Contains 10 numeric values that sum to **1,855**

### data3.csv
Contains 13 numeric values that sum to **2,070**

## 🔧 Configuration

### Worker Pool Size
Default: 4 concurrent workers
- Modify `DefaultWorkerCount` constant in main.go to change worker count

### File List
To process different CSV files, update the `files` slice in the `main()` function:
```go
files := []string{
    "your_file1.csv",
    "your_file2.csv",
    "your_file3.csv",
}
```

## 📈 Expected Output

```
[Progress] 1/3 | File: data1.csv | Total: 1765
[Progress] 2/3 | File: data2.csv | Total: 1855
[Progress] 3/3 | File: data3.csv | Total: 2070
Processing finished successfully
```

## ⚙️ Features

- ✅ **Concurrent Processing**: Multiple CSV files processed simultaneously
- ✅ **Progress Tracking**: Real-time progress updates with atomic counters
- ✅ **Error Handling**: Graceful error handling with detailed error messages
- ✅ **Worker Pool**: Configurable number of concurrent workers
- ✅ **Graceful Degradation**: Invalid rows are skipped with warnings
- ✅ **Resource Management**: Proper cleanup of goroutines and channels
- ✅ **Context Cancellation**: Supports context-based cancellation

## 🛠️ Technical Details

### Concurrency Model
- Uses Go's goroutines and channels for concurrent processing
- Worker pool pattern limits resource usage
- Context cancellation for graceful shutdown

### Error Handling
- Non-blocking error reporting via dedicated error channel
- Invalid CSV rows are logged but don't stop processing
- File operation errors are properly wrapped with context

### Performance Optimizations
- Atomic operations for thread-safe progress tracking
- Channel-based communication to avoid race conditions
- Efficient CSV parsing using encoding/csv package

## 🧪 Testing

Run the application with the provided sample files:
```bash
go run main.go
```

Verify the output matches expected totals:
- data1.csv: 1,765
- data2.csv: 1,855  
- data3.csv: 2,070

## 🔍 Code Quality

The codebase follows Go best practices:
- Proper error wrapping and handling
- Clean separation of concerns
- Comprehensive documentation
- Consistent naming conventions
- Resource cleanup with defer statements

## 📝 CSV File Format

CSV files should contain numeric values in the first column:
```csv
100
250
75
300
```

- Only the first column is processed
- Invalid numeric values are skipped with warnings
- Empty rows are ignored

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Run tests and ensure code quality
5. Submit a pull request

## 📄 License

This project is part of a technical test for Majoo.

---

**Author**: Asnur Ramdani  
**Project**: Majoo Technical Test  
**Date**: January 2026