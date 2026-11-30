package microservicesproject

import (
	"context"
	"errors"
)

type Step struct {
	Name       string
	Do         func(context.Context) error
	Compensate func(context.Context) error
}

// RunSaga সব ধাপ পরপর চালায়; কোনো ধাপ ব্যর্থ হলে আগের সফল ধাপগুলোর Compensate রিভার্স অর্ডারে চালায়।
func RunSaga(ctx context.Context, steps []Step) error {
	var completed []Step
	for _, s := range steps {
		if err := s.Do(ctx); err != nil {
			for i := len(completed) - 1; i >= 0; i-- {
				if completed[i].Compensate != nil {
					_ = completed[i].Compensate(ctx)
				}
			}
			return errors.Join(errors.New("saga aborted at "+s.Name), err)
		}
		completed = append(completed, s)
	}
	return nil
}
