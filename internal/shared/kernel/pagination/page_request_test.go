package pagination

import "testing"

func TestNewPageRequestNormalizesAndComputesOffset(t *testing.T) {
	cases := []struct {
		name       string
		page       int
		limit      int
		wantPage   int
		wantLimit  int
		wantOffset int
	}{
		{"valores válidos", 3, 20, 3, 20, 40},
		{"página zero usa default", 0, 10, DefaultPage, 10, 0},
		{"página negativa usa default", -5, 10, DefaultPage, 10, 0},
		{"limit zero usa default", 2, 0, 2, DefaultLimit, DefaultLimit},
		{"limit acima do máximo é limitado", 1, 500, 1, MaxLimit, 0},
		{"primeira página tem offset zero", 1, 15, 1, 15, 0},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			request := NewPageRequest(testCase.page, testCase.limit)

			if request.Page() != testCase.wantPage {
				t.Errorf("page: esperado %d, obtido %d", testCase.wantPage, request.Page())
			}
			if request.Limit() != testCase.wantLimit {
				t.Errorf("limit: esperado %d, obtido %d", testCase.wantLimit, request.Limit())
			}
			if request.Offset() != testCase.wantOffset {
				t.Errorf("offset: esperado %d, obtido %d", testCase.wantOffset, request.Offset())
			}
		})
	}
}
