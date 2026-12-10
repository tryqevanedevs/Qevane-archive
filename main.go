package main

import (
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "flag"
 "fmt"
 "io"
 "log"
 "net/http"
 "os"
 "path/filepath"
 "regexp"
 "strings"
 "time"
)
var objectID = regexp.MustCompile("^[0-9a-f]{64}$")
func handler(dir string) http.Handler {
 mux := http.NewServeMux()
 mux.HandleFunc("POST /objects",func(w http.ResponseWriter,r *http.Request){
  data,err:=io.ReadAll(http.MaxBytesReader(w,r.Body,2<<20))
  if err!=nil || !json.Valid(data){http.Error(w,"Invalid or oversized JSON",400);return}
  id:=fmt.Sprintf("%x",sha256.Sum256(data))
  tmp,err:=os.CreateTemp(dir,"object-*")
  if err!=nil{http.Error(w,"Storage failure",500);return}
  defer os.Remove(tmp.Name())
  _,err=tmp.Write(data)
  closeErr:=tmp.Close()
  if err!=nil || closeErr!=nil {http.Error(w,"Storage failure",500);return}
  if err=os.Rename(tmp.Name(),filepath.Join(dir,id));err!=nil{http.Error(w,"Storage failure",500);return}
  w.Header().Set("Content-Type","application/json")
  w.WriteHeader(http.StatusCreated)
  json.NewEncoder(w).Encode(map[string]string{"objectId":id})
 })
 mux.HandleFunc("GET /objects/{id}",func(w http.ResponseWriter,r *http.Request){
  id:=r.PathValue("id")
  if !objectID.MatchString(id){http.Error(w,"Invalid object ID",400);return}
  file,err:=os.Open(filepath.Join(dir,id))
  if os.IsNotExist(err){http.NotFound(w,r);return}
  if err!=nil{http.Error(w,"Storage failure",500);return}
  defer file.Close()
  data,err:=io.ReadAll(io.LimitReader(file,(2<<20)+1))
  if err!=nil || len(data)>2<<20 {http.Error(w,"Storage failure",500);return}
  sum:=sha256.Sum256(data)
  if !strings.EqualFold(hex.EncodeToString(sum[:]),id){http.Error(w,"Object integrity failure",500);return}
  w.Header().Set("Content-Type","application/json")
  w.Write(data)
 })
 return mux
}
func main(){
 dir:=flag.String("dir",".qevane-data","storage directory")
 listen:=flag.String("listen","127.0.0.1:8080","listen address")
 flag.Parse()
 if err:=os.MkdirAll(*dir,0700);err!=nil{log.Fatal(err)}
 server:=&http.Server{Addr:*listen,Handler:handler(*dir),ReadHeaderTimeout:5*time.Second,ReadTimeout:15*time.Second,WriteTimeout:15*time.Second,IdleTimeout:60*time.Second,MaxHeaderBytes:16<<10}
 log.Fatal(server.ListenAndServe())
}
