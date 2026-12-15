package rest

import (
	"encoding/json"
	"testing"
)

func TestCreateRecordResponseRecordID(t *testing.T) {
	tests := []struct {
		name string
		body string
		want string
	}{
		{
			name: "numeric record ID",
			body: `{"domain":"example.com","record_id":7257722}`,
			want: "7257722",
		},
		{
			name: "string record ID",
			body: `{"domain":"example.com","record_id":"7257722"}`,
			want: "7257722",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result CreateRecordResponse

			if err := json.Unmarshal([]byte(tt.body), &result); err != nil {
				t.Fatal(err)
			}

			if got := result.RecordID.String(); got != tt.want {
				t.Errorf("RecordID = %q, want %q", got, tt.want)
			}
		})
	}
}
