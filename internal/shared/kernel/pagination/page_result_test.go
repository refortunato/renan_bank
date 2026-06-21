package pagination

import "testing"

func TestNewPageResultDerivesTotalPages(t *testing.T) {
	cases := []struct {
		name           string
		limit          int
		totalItems     int
		wantTotalPages int
	}{
		{"divisão exata", 10, 30, 3},
		{"arredonda para cima", 10, 25, 3},
		{"menos itens que o limit", 10, 4, 1},
		{"sem itens", 10, 0, 0},
		{"um item acima do múltiplo", 10, 31, 4},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			request := NewPageRequest(1, testCase.limit)
			result := NewPageResult([]string{}, request, testCase.totalItems)

			if result.TotalPages() != testCase.wantTotalPages {
				t.Fatalf("totalPages: esperado %d, obtido %d", testCase.wantTotalPages, result.TotalPages())
			}
		})
	}
}

func TestNewPageResultCarriesItemsAndMetadata(t *testing.T) {
	request := NewPageRequest(2, 5)
	items := []int{10, 20, 30}

	result := NewPageResult(items, request, 13)

	if len(result.Items()) != 3 {
		t.Fatalf("esperado 3 itens, obtido %d", len(result.Items()))
	}
	if result.Page() != 2 || result.Limit() != 5 || result.TotalItems() != 13 {
		t.Fatalf("metadados inesperados: page=%d limit=%d total=%d", result.Page(), result.Limit(), result.TotalItems())
	}
	if result.TotalPages() != 3 {
		t.Fatalf("totalPages: esperado 3, obtido %d", result.TotalPages())
	}
}
