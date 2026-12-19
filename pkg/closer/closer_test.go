package closer_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/Melikhov-p/go-project-template/pkg/closer"
)

func TestCloser_CloseLIFO(t *testing.T) {
	t.Parallel()

	var order []string

	c := closer.New()
	for _, name := range []string{"first", "second", "third"} {
		c.Add(name, func(context.Context) error {
			order = append(order, name)

			return nil
		})
	}

	require.NoError(t, c.Close(context.Background()))
	require.Equal(t, []string{"third", "second", "first"}, order)
}

func TestCloser_CloseJoinsErrors(t *testing.T) {
	t.Parallel()

	errBoom := errors.New("boom")
	called := false

	c := closer.New()
	c.Add("ok", func(context.Context) error {
		called = true

		return nil
	})
	c.Add("bad", func(context.Context) error { return errBoom })

	err := c.Close(context.Background())

	require.ErrorIs(t, err, errBoom)
	require.True(t, called, "ошибка одного ресурса не должна останавливать остальные")
}

func TestCloser_CloseIsIdempotent(t *testing.T) {
	t.Parallel()

	calls := 0

	c := closer.New()
	c.Add("res", func(context.Context) error {
		calls++

		return nil
	})

	require.NoError(t, c.Close(context.Background()))
	require.NoError(t, c.Close(context.Background()))
	require.Equal(t, 1, calls)
}
