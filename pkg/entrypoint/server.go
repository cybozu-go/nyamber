package entrypoint

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"os"
	"os/exec"
	"sync"
	"time"

	"github.com/cybozu-go/nyamber/pkg/constants"
	"github.com/go-logr/logr"
	"golang.org/x/sync/errgroup"
)

// Timeouts of the HTTP server.
const (
	readHeaderTimeout = 30 * time.Second
	idleTimeout       = 30 * time.Second
)

type StatusResponse struct {
	Jobs []JobState `json:"jobs"`
}

type JobState struct {
	Name      string `json:"name"`
	Status    string `json:"status"`
	StartTime string `json:"startTime,omitempty"`
	EndTime   string `json:"endTime,omitempty"`
}

const (
	JobStatusPending   = "Pending"
	JobStatusRunning   = "Running"
	JobStatusCompleted = "Completed"
	JobStatusFailed    = "Failed"
)

type Job struct {
	Name    string
	Command string
	Args    []string
}

type Runner struct {
	listenAddr string
	logger     logr.Logger
	jobs       []Job

	mutex     sync.Mutex
	jobStates []JobState
}

func NewRunner(listenAddr string, logger logr.Logger, jobs []Job) *Runner {
	runner := &Runner{
		listenAddr: listenAddr,
		logger:     logger,
		jobs:       jobs,
		jobStates:  make([]JobState, len(jobs)),
	}
	for i, job := range jobs {
		runner.jobStates[i].Name = job.Name
		runner.jobStates[i].Status = JobStatusPending
	}
	return runner
}

// Run runs the jobs and serves their status until ctx is canceled.
// It keeps serving the status after the jobs finish.
func (r *Runner) Run(ctx context.Context) error {
	mux := http.NewServeMux()
	mux.Handle("/"+constants.StatusEndPoint, http.HandlerFunc(r.statusHandler))
	server := &http.Server{
		Addr:              r.listenAddr,
		Handler:           mux,
		ReadHeaderTimeout: readHeaderTimeout,
		IdleTimeout:       idleTimeout,
	}
	ln, err := net.Listen("tcp", r.listenAddr)
	if err != nil {
		return err
	}
	r.logger.Info("entrypoint server start")

	g, ctx := errgroup.WithContext(ctx)
	g.Go(func() error {
		return r.runJobs(ctx)
	})
	g.Go(func() error {
		<-ctx.Done()
		return server.Shutdown(context.Background())
	})
	g.Go(func() error {
		if err := server.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	})
	return g.Wait()
}

func (r *Runner) runJobs(ctx context.Context) error {
	for i, job := range r.jobs {
		r.logger.Info("execute job", "job_name", job.Name)
		startTime := time.Now().UTC().Format(time.RFC3339)
		r.mutex.Lock()
		r.jobStates[i].StartTime = startTime
		r.jobStates[i].Status = JobStatusRunning
		r.mutex.Unlock()

		cmd := exec.CommandContext(ctx, job.Command, job.Args...)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		err := cmd.Run()
		endTime := time.Now().UTC().Format(time.RFC3339)
		if err != nil {
			r.logger.Error(err, "job execution error", "job_name", job.Name)
			r.mutex.Lock()
			r.jobStates[i].EndTime = endTime
			r.jobStates[i].Status = JobStatusFailed
			r.mutex.Unlock()
			return nil
		}

		r.logger.Info("job completed", "job_name", job.Name)
		r.mutex.Lock()
		r.jobStates[i].EndTime = endTime
		r.jobStates[i].Status = JobStatusCompleted
		r.mutex.Unlock()
	}
	return nil
}

func (r *Runner) statusHandler(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	r.mutex.Lock()
	resp := &StatusResponse{Jobs: r.jobStates}
	data, err := json.Marshal(resp)
	r.mutex.Unlock()
	if err != nil {
		r.logger.Error(err, "status handler")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Write(data)
}
