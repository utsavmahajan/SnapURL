package utils

import "testing"

func TestValidatePassword(t *testing.T) {
	tests := []struct {
		name      string
		password  string
		wantValid bool
		wantMsg   string
	}{
		{"valid password", "Password@123", true, "valid"},
		{"too short", "Ab1@", false, "password must be at least 8 characters"},
		{"no uppercase", "password@123", false, "password must contain at least 1 uppercase letter"},
		{"no number", "Password@abcd", false, "password must contain at least 1 number"},
		{"no special char", "Password1234", false, "password must contain at least 1 special character @$!%*?&"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotValid, gotMsg := ValidatePassword(tc.password)

			if gotValid != tc.wantValid {
				t.Errorf("valid = %v, want %v", gotValid, tc.wantValid)
			}
			if gotMsg != tc.wantMsg {
				t.Errorf("msg = %q, want %q", gotMsg, tc.wantMsg)
			}
		})
	}
}

func TestGenerateToken(t *testing.T) {
	tests := []struct {
		name      string
		userID    int64
		email     string
		wantValid bool
	}{
		{"Valid Details", 1, "test@gmail.com", true},
		{"Invalid Email Missing Domain Name", 1, "test.com", false},
		{"Invalid Email Missing TLD", 1, "test@gmail", false},
		{"Negative User ID", -1, "test@gmail.com", false},
	}
	secretkey := "Test_key@"
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := GenerateToken(tc.email, tc.userID, secretkey)
			if err != nil && tc.wantValid == true {
				t.Errorf("Failed To Genrate Token : %v ", err)
			}
		})
	}

}

func TestVerifyToken(t *testing.T) {
	secretkey := "Test_key@"
	token, err := GenerateToken("test@gmail.com", 1, secretkey)
	token = "Bearer " + token
	if err != nil {
		t.Errorf("Failed To Create Token : %v ", err)
	} else if token == "" {
		t.Error("Token Came Out To be Empty")
	}
	uid, err := VerifyToken(token, secretkey)
	if err != nil {
		t.Errorf("Failed To verify Token : %v ", err)
	} else if uid != 1 {
		t.Error("Wrong User ID")
	}
}
