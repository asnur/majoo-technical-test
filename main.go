package main

import (
	"context"
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"sync"
	"sync/atomic"
)

const (
	// DefaultWorkerCount sets the number of concurrent workers
	DefaultWorkerCount = 4
)

// Job represents a CSV processing task
type Job struct {
	FilePath string
}

// Result represents the output of processing a CSV file
type Result struct {
	File  string
	Total int
}

// Progress tracks the processing progress across multiple files
type Progress struct {
	total     int32
	processed int32
}

// NewProgress creates a new progress tracker
func NewProgress(total int) *Progress {
	return &Progress{total: int32(total)}
}

// Listen monitors results and displays progress
func (p *Progress) Listen(results <-chan Result) {
	for res := range results {
		atomic.AddInt32(&p.processed, 1)
		fmt.Printf(
			"[Progress] %d/%d | File: %s | Total: %d\n",
			atomic.LoadInt32(&p.processed),
			p.total,
			res.File,
			res.Total,
		)
	}
}

// CSVProcessor handles CSV file processing with concurrent workers
type CSVProcessor struct {
	workerCount int
	files       []string
}

// NewCSVProcessor creates a new CSV processor
func NewCSVProcessor(files []string) *CSVProcessor {
	return &CSVProcessor{
		workerCount: DefaultWorkerCount,
		files:       files,
	}
}

// Process executes the CSV processing pipeline
func (cp *CSVProcessor) Process() error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Create channels
	jobs := make(chan Job)
	results := make(chan Result)
	errors := make(chan error)

	var wg sync.WaitGroup

	// Initialize progress tracker
	progress := NewProgress(len(cp.files))
	go progress.Listen(results)

	// Start workers
	for i := 0; i < cp.workerCount; i++ {
		wg.Add(1)
		go cp.worker(ctx, i, jobs, results, errors, &wg)
	}

	// Start error listener
	go cp.errorListener(errors)

	// Dispatch jobs
	cp.dispatchJobs(jobs)

	// Wait for completion and cleanup
	wg.Wait()
	close(results)
	close(errors)

	fmt.Println("Processing finished successfully")
	return nil
}

// dispatchJobs sends all file processing jobs to workers
func (cp *CSVProcessor) dispatchJobs(jobs chan<- Job) {
	defer close(jobs)

	for _, file := range cp.files {
		jobs <- Job{FilePath: file}
	}
}

// errorListener handles errors from workers
func (cp *CSVProcessor) errorListener(errors <-chan error) {
	for err := range errors {
		fmt.Printf("ERROR: %v\n", err)
	}
}

func main() {
	files := []string{
		"data1.csv",
		"data2.csv",
		"data3.csv",
	}

	processor := NewCSVProcessor(files)
	if err := processor.Process(); err != nil {
		fmt.Printf("Failed to process CSV files: %v\n", err)
		os.Exit(1)
	}
}

// ProcessCSV reads and processes a CSV file, summing values in the first column
func ProcessCSV(path string) (int, error) {
	file, err := os.Open(path)
	if err != nil {
		return 0, fmt.Errorf("failed to open file %s: %w", path, err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return 0, fmt.Errorf("failed to read CSV file %s: %w", path, err)
	}

	total := 0
	for i, row := range records {
		if len(row) == 0 {
			continue
		}

		val, err := strconv.Atoi(row[0])
		if err != nil {
			// Log invalid rows but continue processing gracefully
			fmt.Printf("Warning: Invalid value in %s at row %d: %s\n", path, i+1, row[0])
			continue
		}
		total += val
	}

	return total, nil
}

// worker processes jobs from the jobs channel
func (cp *CSVProcessor) worker(
	ctx context.Context,
	id int,
	jobs <-chan Job,
	results chan<- Result,
	errors chan<- error,
	wg *sync.WaitGroup,
) {
	defer wg.Done()

	for {
		select {
		case <-ctx.Done():
			return
		case job, ok := <-jobs:
			if !ok {
				return
			}

			total, err := ProcessCSV(job.FilePath)
			if err != nil {
				errors <- fmt.Errorf("worker %d failed to process %s: %w", id, job.FilePath, err)
				continue
			}

			results <- Result{
				File:  job.FilePath,
				Total: total,
			}
		}
	}
}
