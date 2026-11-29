package auth

import "testing"

func TestEncryptDecrypt(t *testing.T) {
	plain := "VGA_EMAIL=a@example.com\nVGA_PASSWORD=secret\n"
	enc, err := Encrypt(plain, "passphrase")
	if err != nil {
		t.Fatal(err)
	}
	if enc == plain {
		t.Fatal("expected ciphertext")
	}
	dec, err := Decrypt(enc, "passphrase")
	if err != nil {
		t.Fatal(err)
	}
	if dec != plain {
		t.Fatalf("got %q", dec)
	}
}
