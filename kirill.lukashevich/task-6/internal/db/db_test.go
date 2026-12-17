package db_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/k1ryusha-13/task-6/internal/db"
)

var errDatabase = errors.New("database unavailable")

type namesMethod struct {
	name  string
	query string
	call  func(db.DBService) ([]string, error)
	want  []string
}

func TestNames(t *testing.T) {
	t.Parallel()

	methods := []namesMethod{
		{"GetNames", "SELECT name FROM users", db.DBService.GetNames, []string{"Anna", "Ivan", "Anna"}},
		{"GetUniqueNames", "SELECT DISTINCT name FROM users", db.DBService.GetUniqueNames, []string{"Anna", "Ivan"}},
	}

	for _, method := range methods {
		t.Run(method.name, func(t *testing.T) {
			t.Parallel()

			testNameResults(t, method)
			testNameErrors(t, method)
		})
	}
}

func testNameResults(t *testing.T, method namesMethod) {
	t.Helper()

	cases := []struct {
		name string
		want []string
	}{
		{name: "returns names", want: method.want},
		{name: "empty result", want: nil},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			service, query := expectQuery(t, method.query)

			rows := sqlmock.NewRows([]string{"name"})
			for _, name := range tc.want {
				rows.AddRow(name)
			}

			query.WillReturnRows(rows).RowsWillBeClosed()

			got, err := method.call(service)
			if err != nil || !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got (%v, %v), want (%v, nil)", got, err, tc.want)
			}
		})
	}
}

func expectQuery(t *testing.T, query string) (db.DBService, *sqlmock.ExpectedQuery) {
	t.Helper()

	conn, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		mock.ExpectClose()

		if err := conn.Close(); err != nil {
			t.Error(err)
		}

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Error(err)
		}
	})

	return db.New(conn), mock.ExpectQuery(query)
}

func testNameErrors(t *testing.T, method namesMethod) {
	t.Helper()

	cases := []struct {
		name   string
		setup  func(*sqlmock.ExpectedQuery)
		prefix string
		cause  error
	}{
		{
			name: "query fails",
			setup: func(query *sqlmock.ExpectedQuery) {
				query.WillReturnError(errDatabase)
			},
			prefix: "db query:",
			cause:  errDatabase,
		},
		{
			name: "scan fails",
			setup: func(query *sqlmock.ExpectedQuery) {
				rows := sqlmock.NewRows([]string{"name"}).AddRow(nil)

				query.WillReturnRows(rows).RowsWillBeClosed()
			},
			prefix: "rows scanning:",
		},
		{
			name: "reading rows fails",
			setup: func(query *sqlmock.ExpectedQuery) {
				rows := sqlmock.NewRows([]string{"name"}).
					AddRow("Anna").
					AddRow("Ivan").
					RowError(1, errDatabase)

				query.WillReturnRows(rows).RowsWillBeClosed()
			},
			prefix: "rows error:",
			cause:  errDatabase,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			service, query := expectQuery(t, method.query)

			tc.setup(query)

			got, err := method.call(service)
			if got != nil || err == nil || !strings.HasPrefix(err.Error(), tc.prefix) {
				t.Fatalf("got (%v, %v), want nil and an error starting with %q", got, err, tc.prefix)
			}

			if tc.cause != nil && !errors.Is(err, tc.cause) {
				t.Fatalf("got error %v, want wrapped %v", err, tc.cause)
			}
		})
	}
}
