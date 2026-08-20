package main

import (
	"context"
	"fmt"
	"sync"
	"time"

	"codeup.aliyun.com/65b21d33076e069afe3d3253/zeus/grpool"
)

type Service struct {
	pool *grpool.GrPool
}

func NewService(size int) (*Service, error) {
	pool, err := grpool.NewPool(size)
	if err != nil {
		return nil, err
	}
	return &Service{pool: pool}, nil
}

func (s *Service) Close() error {
	return s.pool.Release()
}

func (s *Service) Process(name string) error {
	return s.pool.Submit(func() {
		fmt.Printf("[%s] processing\n", name)
		time.Sleep(200 * time.Millisecond)
		fmt.Printf("[%s] done\n", name)
	})
}

func main() {
	fmt.Println("grpool demo start")

	svc, err := NewService(3)
	if err != nil {
		panic(err)
	}
	defer func() {
		if err := svc.Close(); err != nil {
			fmt.Printf("close service failed: %v\n", err)
		}
	}()

	var wg sync.WaitGroup
	for i := 1; i <= 6; i++ {
		id := i
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := svc.Process(fmt.Sprintf("task-%d", id)); err != nil {
				fmt.Printf("submit failed: %v\n", err)
			}
		}()
	}

	wg.Wait()
	fmt.Printf("pool stats: running=%d free=%d cap=%d\n", svc.pool.Running(), svc.pool.Free(), svc.pool.Cap())

	fmt.Println("run task group")
	ctx := context.Background()
	tasks := []grpool.TaskE{
		func(ctx context.Context) error {
			fmt.Println("step 1")
			return nil
		},
		func(ctx context.Context) error {
			fmt.Println("step 2")
			return nil
		},
		func(ctx context.Context) error {
			fmt.Println("step 3")
			return nil
		},
	}
	if err := grpool.RunTask(ctx, tasks...); err != nil {
		fmt.Printf("task group failed: %v\n", err)
	}

	fmt.Println("grpool demo finished")
}
