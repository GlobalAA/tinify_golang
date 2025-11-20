package optimizer

import "fmt"

type optimizeError struct {
	MaxOfProcessed int
	NumberOfFiles  int
}

func (e *optimizeError) Error() string {
	return fmt.Sprintf("Not enough tokens to process this number of files. Maximum number of processes: %d, number of files: %d", e.MaxOfProcessed, e.NumberOfFiles)
}
