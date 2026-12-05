package bloomfilter

import (
	"context"
	"crypto/sha256"
	"crypto/sha3"
	"encoding/binary"
	"log"
	"time"
	localdatabase "github.com/SnapURL/DB"
)

const blockSize uint64 = 95850

func BloomCheck(str string,hashtimes uint) bool{
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	Client := localdatabase.GetRedisClient()
	indexBlock := hashindex(str,hashtimes)
	for i := range hashtimes{
		bit , err := Client.GetBit(ctx,"bloom:urls",int64(indexBlock[i])).Result()
		if err != nil{
			log.Printf("Unable to get the bit from Redis %s\n",err.Error())
		}
		if bit != 1{
			return false
		}
	}
	return true
}

func BloomInsert(str string,hashtimes uint) error{
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	Client := localdatabase.GetRedisClient()
	indexBlock := hashindex(str,hashtimes)
	for i := range hashtimes{
		err := Client.SetBit(ctx,"bloom:urls",int64(indexBlock[i]),1).Err()
		if err != nil{
			return err
		}
	}
	return nil
}

func hashindex(str string,hashtimes uint) []uint64{
	sha256Hasher := sha256.New()
	sha3Hasher := sha3.New256()
	sha256Hasher.Write([]byte(str))
	sha3Hasher.Write([]byte(str))
	hash256Bytes := sha256Hasher.Sum(nil)
	hash3Bytes := sha3Hasher.Sum(nil)
	h1 := binary.BigEndian.Uint64(hash256Bytes[0:8])
	h2 := binary.BigEndian.Uint64(hash3Bytes[0:8])
	indexBlock := make([]uint64 , hashtimes)
	for i := range(hashtimes){
		index := h1 + uint64(i)*h2
		indexBlock[i] = index % blockSize
	}
	return indexBlock
}
