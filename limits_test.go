package main

import (
 "bytes"
 "crypto/sha256"
 "fmt"
 "net/http"
 "net/http/httptest"
 "os"
 "path/filepath"
 "testing"
)
func TestCorruptionAndMissingObjects(t *testing.T) {
 dir:=t.TempDir()
 h:=handler(dir)
 id:=fmt.Sprintf("%x",sha256.Sum256([]byte("{}")))
 w:=httptest.NewRecorder()
 h.ServeHTTP(w,httptest.NewRequest("GET","/objects/"+id,nil))
 if w.Code!=http.StatusNotFound {t.Fatal(w.Code)}
 if err:=os.WriteFile(filepath.Join(dir,id),[]byte("[]"),0600);err!=nil{t.Fatal(err)}
 w=httptest.NewRecorder()
 h.ServeHTTP(w,httptest.NewRequest("GET","/objects/"+id,nil))
 if w.Code!=http.StatusInternalServerError {t.Fatal(w.Code)}
}
func TestOversizedAndInvalidID(t *testing.T) {
 h:=handler(t.TempDir())
 w:=httptest.NewRecorder()
 h.ServeHTTP(w,httptest.NewRequest("POST","/objects",bytes.NewReader(make([]byte,(2<<20)+1))))
 if w.Code!=400{t.Fatal(w.Code)}
 w=httptest.NewRecorder()
 h.ServeHTTP(w,httptest.NewRequest("GET","/objects/not-an-id",nil))
 if w.Code!=400{t.Fatal(w.Code)}
}
