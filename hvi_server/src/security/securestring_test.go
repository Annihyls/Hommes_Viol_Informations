package security

import "testing"

func TestNewSecureString(t *testing.T) {

	t.Run("must create an empty secure string when empty string", func(t *testing.T) {
		sstring := NewSecureString("")
		if sstring.content != nil {
			t.Error("sstring.content != nil; want nil")
		}
		if sstring.destroyed == true {
			t.Error("sstring.destroyed == true; want false")
		}
	})

	t.Run("must create an empty secure string when blank", func(t *testing.T) {
		sstring := NewSecureString("        ")
		if sstring.content != nil {
			t.Error("sstring.content != nil; want nil")
		}
		if sstring.destroyed == true {
			t.Error("sstring.destroyed == true; want false")
		}
	})

	t.Run("must create a secure string of the parameter string", func(t *testing.T) {
		sstring := NewSecureString("titi")
		if sstring.content == nil {
			t.Error("sstring.content == nil; want []byte")
		}
		if sstring.destroyed == true {
			t.Error("sstring.destroyed == true; want false")
		}
	})
}

func TestIsSecureStringEmpty(t *testing.T) {

	t.Run("must be true if the content of secure string is nil", func(t *testing.T) {
		wanted := true
		sstring := SecureString{content: nil, destroyed: false}
		result := sstring.IsEmpty()
		if result != wanted {
			t.Error("have false; want true")
		}
	})

	t.Run("must be true if the secure string is destroyed", func(t *testing.T) {
		wanted := true
		sstring := SecureString{content: []byte{'b', 't', 'p'}, destroyed: true}
		result := sstring.IsEmpty()
		if result != wanted {
			t.Error("have false; want true")
		}
	})

	t.Run("must be false for a non-empty secure string", func(t *testing.T) {
		wanted := false
		sstring := SecureString{content: []byte{'b', 't', 'p'}, destroyed: false}
		result := sstring.IsEmpty()
		if result != wanted {
			t.Error("have true; want false")
		}
	})
}

func TestGetSecureStringContent(t *testing.T) {
	t.Run("must return nil if the secure string content is nil", func(t *testing.T) {
		sstring := SecureString{content: nil, destroyed: false}
		result := sstring.GetContent()
		if result != nil {
			t.Error("have []byte; want nil")
		}
	})

	t.Run("must return nil if the secure string is destroyed", func(t *testing.T) {
		sstring := SecureString{content: []byte{'b', 't', 'p'}, destroyed: true}
		result := sstring.GetContent()
		if result != nil {
			t.Error("have []byte; want nil")
		}
	})

	t.Run("must return the content of a secure string", func(t *testing.T) {
		sstring := SecureString{content: []byte{'b', 't', 'p'}, destroyed: false}
		result := sstring.GetContent()
		if result == nil {
			t.Error("have nil; want []byte")
		}
	})
}

func TestDestroySecureString(t *testing.T) {

	t.Run("must succeed even if the secure string is empty", func(t *testing.T) {
		sstring := SecureString{content: nil, destroyed: false}
		sstring.Destroy()
		if sstring.content != nil {
			t.Error("sstring.content = []byte; want nil")
		}
		if !sstring.destroyed {
			t.Error("sstring.destroyed = false; want true")
		}
	})

	t.Run("must succeed for a secure string", func(t *testing.T) {
		sstring := NewSecureString("MySecure String")
		sstring.Destroy()
		if sstring.content != nil {
			t.Error("sstring.content = []byte; want nil")
		}
		if !sstring.destroyed {
			t.Error("sstring.destroyed = false; want true")
		}
	})
}
