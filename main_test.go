package main
import (
 "bytes"
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "testing"
)
func TestRoundTrip(t *testing.T){
 h:=handler(t.TempDir())
 body:=[]byte(`{"payload":{"number":42}}`)
 w:=httptest.NewRecorder()
 h.ServeHTTP(w,httptest.NewRequest("POST","/objects",bytes.NewReader(body)))
 if w.Code!=http.StatusCreated{t.Fatal(w.Code)}
 var result map[string]string
 if err:=json.Unmarshal(w.Body.Bytes(),&result);err!=nil{t.Fatal(err)}
 w=httptest.NewRecorder()
 h.ServeHTTP(w,httptest.NewRequest("GET","/objects/"+result["objectId"],nil))
 if w.Code!=200 || !bytes.Equal(w.Body.Bytes(),body){t.Fatal("Round trip failed")}
}
func TestInvalidJSON(t *testing.T){
 w:=httptest.NewRecorder()
 handler(t.TempDir()).ServeHTTP(w,httptest.NewRequest("POST","/objects",bytes.NewBufferString("invalid")))
 if w.Code!=400{t.Fatal(w.Code)}
}
