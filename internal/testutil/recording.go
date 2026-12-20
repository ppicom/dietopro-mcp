package testutil

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

type Recording struct {
	Dir string
}

func validatePlan(data []byte) error {
	var plan struct {
		Days []map[string]json.RawMessage `json:"dietas"`
	}
	if json.Unmarshal(data, &plan) != nil || len(plan.Days) != 7 {
		return errors.New("expected a Dietopro plan with seven days")
	}
	for _, day := range plan.Days {
		if len(day) == 0 {
			return errors.New("recorded plan contains an empty day")
		}
	}
	return checkSchema(data)
}

func (r Recording) Plan(ctx context.Context) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	data, err := os.ReadFile(filepath.Join(r.Dir, "plan.json"))
	if err != nil {
		return nil, err
	}
	if err := validatePlan(data); err != nil {
		return nil, err
	}
	return data, nil
}

func (r Recording) save(data []byte) error {
	if err := validatePlan(data); err != nil {
		return err
	}
	if err := os.MkdirAll(r.Dir, 0700); err != nil {
		return err
	}
	info, err := os.Lstat(r.Dir)
	if err != nil {
		return err
	}
	if !info.IsDir() || info.Mode().Perm()&0077 != 0 {
		return errors.New("recordings require a private directory with mode 0700")
	}
	tmp, err := os.CreateTemp(r.Dir, ".plan-*")
	if err != nil {
		return err
	}
	_, writeErr := tmp.Write(data)
	if err := errors.Join(writeErr, tmp.Close()); err != nil {
		return errors.Join(err, os.Remove(tmp.Name()))
	}
	if err := os.Rename(tmp.Name(), filepath.Join(r.Dir, "plan.json")); err != nil {
		return errors.Join(err, os.Remove(tmp.Name()))
	}
	return nil
}
