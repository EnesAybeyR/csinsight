package config

import (
	"os"
	"testing"
)

func TestLoad(t *testing.T) {
	t.Run("PORT tanimli degilse varsayilan 8080 donmeli", func(t *testing.T) {
		t.Setenv("PORT", "")

		if err := os.Unsetenv("PORT"); err != nil {
			t.Fatalf("PORT kaldirilamadi: %v", err)
		}

		port, err := Load()

		if err != nil {
			t.Fatalf("hata beklenmiyordu, alinan: %v", err)
		}

		if port != 8080 {
			t.Errorf("beklenen 8080, alinan: %d", port)
		}
	})

	t.Run("gecerli PORT degeri donmeli", func(t *testing.T) {
		t.Setenv("PORT", "8000")

		port, err := Load()
		if err != nil {
			t.Fatalf("hata beklenmiyordu, alinan: %v", err)
		}
		if port != 8000 {
			t.Errorf("beklenen 8000, alinan: %d", port)
		}
	})

	t.Run("sayi olmayan PORT hata donmeli", func(t *testing.T) {
		t.Setenv("PORT", "abc")

		_, err := Load()
		if err == nil {
			t.Fatal("hata bekleniyordu ama nil dondu")
		}
	})

	t.Run("aralik disi PORT hata donmeli", func(t *testing.T) {
		t.Setenv("PORT", "65536")

		_, err := Load()
		if err == nil {
			t.Fatal("hata bekleniyordu ama nil dondu")
		}
	})
}
