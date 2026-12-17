package db_test

import (
	"reflect"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/k1ryusha-13/task-6/internal/db"
)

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
