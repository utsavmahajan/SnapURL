package models

import (
	"log"
	"time"

	db "github.com/SnapURL/DB"
	utils "github.com/SnapURL/utils"
)

func CreateUsers(name string, email string, password string, otp int) error {
	log.Println("Hashing password")
	password, err := utils.HashPassword(password)
	if err != nil {
		return err
	}
	log.Println("Password hashed")

	query := `INSERT INTO users(name,email,password,verification_code,verification_expires_at)
	          VALUES($1,$2,$3,$4,$5)`

	expiresAt := time.Now().Add(15 * time.Minute)

	log.Println("About to execute INSERT")
	_, err = db.DB.Exec(query, name, email, password, otp, expiresAt)
	if err != nil {
		log.Printf("INSERT failed: %v", err)
		return err
	}
	log.Println("INSERT completed")

	return nil
}

func ResetPassword(email, password string) (int64, error) {
	hashedPassword, err := utils.HashPassword(password)
	if err != nil {
		return 0, err
	}
	query := `
	UPDATE users 
		SET password = $1
		WHERE email = $2 
		RETURNING id
	`
	var userID int64
	err = db.DB.QueryRow(query, hashedPassword, email).Scan(&userID)
	if err != nil {
		return 0, err
	}
	return userID, nil
}

func DeleteUser(id int) error {
	query := `DELETE FROM users
	WHERE id = $1`
	_, err := db.DB.Exec(query, id)
	return err
}

func GetUserDetail(email string) (id int, password string, err error) {
	query := `SELECT id,password FROM users
	WHERE email = $1`
	err = db.DB.QueryRow(query, email).Scan(&id, &password)
	return
}

func GetOtp(email string) (int, int, time.Time, error) {
	var otp, userid int
	var exptime time.Time
	query := "Select verification_code,id,verification_expires_at FROM users WHERE email = $1"
	err := db.DB.QueryRow(query, email).Scan(&otp, &userid, &exptime)
	if err != nil {
		return 0, 0, time.Now(), err
	}
	return otp, userid, exptime, nil
}

func SetFlag(email string) error {
	query := `UPDATE users
	SET is_verified = TRUE
	WHERE email = $1`
	_, err := db.DB.Exec(query, email)
	return err
}

func SetOTPandTime(email string, otp int) error {
	query := `UPDATE users
	SET verification_code = $1 , verification_expires_at = $2
	WHERE email = $3`
	_, err := db.DB.Exec(query, otp, time.Now().Add(15*time.Minute), email)
	return err
}
