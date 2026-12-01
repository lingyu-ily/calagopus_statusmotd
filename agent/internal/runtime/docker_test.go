package runtime

import "testing"

func TestServerUUIDFromWingsContainerNames(t *testing.T) {
	uuid := "123e4567-e89b-42d3-a456-426614174000"
	for _, name := range []string{"/" + uuid, "/survival." + uuid} {
		if got := serverUUID([]string{name}); got != uuid {
			t.Fatalf("%q => %q", name, got)
		}
	}
	if got := serverUUID([]string{"/not-a-server"}); got != "" {
		t.Fatal(got)
	}
}
