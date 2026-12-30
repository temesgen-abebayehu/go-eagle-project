package workerpool

import (
	"context"
	"errors"
	"log"
	"sync"
	"time"
)

const (
	defaultWorkerCount = 4
	defaultQueueSize   = 100
)

var (
	ErrPoolNotStarted = errors.New("worker pool is not started")
	ErrPoolStopped    = errors.New("worker pool is stopped")
)

type WorkerPool struct {
	tasks chan Task

	workerCount int
	workers     sync.WaitGroup

	ctx    context.Context
	cancel context.CancelFunc

	mu      sync.Mutex
	started bool
	stopped bool
	logger  *log.Logger
}

func New(workerCount, queueSize int, logger *log.Logger) *WorkerPool {
	if workerCount <= 0 {
		workerCount = defaultWorkerCount
	}
	if queueSize <= 0 {
		queueSize = defaultQueueSize
	}
	if logger == nil {
		logger = log.Default()
	}

	ctx, cancel := context.WithCancel(context.Background())

	return &WorkerPool{
		tasks:       make(chan Task, queueSize),
		workerCount: workerCount,
		ctx:         ctx,
		cancel:      cancel,
		logger:      logger,
	}
}

func (p *WorkerPool) Start() {
	p.mu.Lock()
	if p.started || p.stopped {
		p.mu.Unlock()
		return
	}
	p.started = true
	p.mu.Unlock()

	for i := 0; i < p.workerCount; i++ {
		p.workers.Add(1)
		go p.runWorker(i)
	}
	p.logger.Printf("worker pool started with %d workers", p.workerCount)
}

func (p *WorkerPool) Submit(task Task) error {
	if task == nil {
		return errors.New("worker pool task cannot be nil")
	}

	p.mu.Lock()
	started := p.started
	stopped := p.stopped
	p.mu.Unlock()

	if !started {
		return ErrPoolNotStarted
	}
	if stopped {
		return ErrPoolStopped
	}

	select {
	case <-p.ctx.Done():
		return ErrPoolStopped
	case p.tasks <- task:
		return nil
	}
}

func (p *WorkerPool) Stop(ctx context.Context) error {
	p.mu.Lock()
	if !p.stopped {
		p.stopped = true
		p.cancel()
	}
	p.mu.Unlock()

	done := make(chan struct{})
	go func() {
		p.workers.Wait()
		close(done)
	}()

	select {
	case <-done:
		p.logger.Printf("worker pool stopped")
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (p *WorkerPool) runWorker(workerID int) {
	defer p.workers.Done()
	p.logger.Printf("worker %d started", workerID)
	defer p.logger.Printf("worker %d stopped", workerID)

	for {
		select {
		case <-p.ctx.Done():
			return
		case task := <-p.tasks:
			p.executeTask(workerID, task)
		}
	}
}

func (p *WorkerPool) executeTask(workerID int, task Task) {
	startedAt := time.Now()
	p.logger.Printf("worker %d started task", workerID)
	defer func() {
		if recovered := recover(); recovered != nil {
			p.logger.Printf("worker %d recovered from task panic: %v", workerID, recovered)
		}
		p.logger.Printf("worker %d finished task in %s", workerID, time.Since(startedAt))
	}()

	if err := task(p.ctx); err != nil {
		p.logger.Printf("worker %d task failed: %v", workerID, err)
	}
}
