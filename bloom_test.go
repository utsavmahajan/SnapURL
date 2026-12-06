package main

import (
	"log"
	"os"
	"testing"

	BF "github.com/SnapURL/BloomFilter"
	_ "github.com/SnapURL/config"
	"github.com/joho/godotenv"
)

func TestBloomInsertAndBloomInsert(t *testing.T) {
	godotenv.Load()
	if os.Getenv("REDIS_URL") == "" {
		log.Println("Conn Str Is Empty")
	}

	err := BF.BloomInsert("Test_String", 7)
	if err != nil {
		t.Errorf("Failed To Insert Short Code In Redis : %v", err)
	}
	if BF.BloomCheck("Test_String", 7) != true {
		t.Error("Bloom Filter isn't Functioning as it should")
	}
}
