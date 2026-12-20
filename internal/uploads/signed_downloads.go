package uploads

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
)

const signedDownloadTTL = 5 * time.Minute

func CreateSignedDownloadPath(signingKey [32]byte, fileID int64, now time.Time) string {
	expires := now.Unix() + int64(signedDownloadTTL.Seconds())
	signature := signDownload(signingKey, fileID, expires)
	return fmt.Sprintf("/files/%d/signed-download?expires=%d&signature=%s", fileID, expires, signature)
}

func VerifySignedDownload(key [32]byte, fileID int64, expiresValue, signature string, now time.Time) bool {
	provided, err := hex.DecodeString(signature)
	if err != nil {
		return false
	}
	if expiresValue == "" || strings.Trim(expiresValue, "0123456789") != "" || len(signature) != 64 {
		return false
	}
	expires, err := strconv.ParseInt(expiresValue, 10, 64)
	if err != nil || expires <= now.Unix() {
		return false
	}

	expected  := signDownload(key, fileID, expires)
	h, _ := hex.DecodeString(expected)
	return subtle.ConstantTimeCompare(h, provided) == 1

}

func signDownload(key [32]byte, fileID, expiration int64) string {
	mac := hmac.New(sha256.New, key[:])
	payload := fmt.Sprintf("GET\n/files/%d/signed-download\n%d", fileID, expiration)
	mac.Write([]byte(payload))
	sig := hex.EncodeToString(mac.Sum(nil))
	return sig
}
