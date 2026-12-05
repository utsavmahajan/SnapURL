package models

import (
	"strings"

	db "github.com/SnapURL/DB"
	"github.com/thanhpk/randstr"
)

func InsertRow(url string, userID int) (string, error) {
	str := randstr.String(5)
	query := `INSERT INTO urls(short_code,url,userid)
	VALUES ($1,$2,$3)`
	_, err := db.DB.Exec(query, str, url, userID)
	if err != nil {
		return "", err
	}
	return str, nil
}

func ShowAllURL(userID int) ([]string, []string, error) {
	query := `SELECT short_code,url FROM urls
	WHERE userid = $1`
	var shortcode, URL []string
	rows, err := db.DB.Query(query, userID)
	if err != nil {
		return []string{}, []string{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var sc, longURL string
		err = rows.Scan(&sc, &longURL)
		if err != nil {
			return shortcode, URL, err
		}
		shortcode = append(shortcode, sc)
		URL = append(URL, longURL)
	}
	return shortcode, URL, nil
}

func DeleteByID(userID int) error {
	query := `DELETE FROM urls
	WHERE userid = $1`
	_, err := db.DB.Exec(query, userID)
	return err
}

func DeleteBySC(shortcode string,userID int) error {
	query := `DELETE FROM urls
	WHERE userid = $1 AND short_code = $2`
	shortcode = strings.TrimPrefix(shortcode, "/")
	_, err := db.DB.Exec(query,userID,shortcode)
	return err
}

func GetURL(shortcode string) (string, error) {
	query := `SELECT url FROM urls
	WHERE short_code = $1`
	var url string
	err := db.DB.QueryRow(query, shortcode).Scan(&url)
	if err != nil {
		return "", err
	}
	return url, nil
}
