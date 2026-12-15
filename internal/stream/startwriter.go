package stream

import ("errors";"io")

// StartWriter gates the stream until a candidate SPS and normalizes Annex B
// delimiters across writes. It does not parse internal Gwell framing.
type StartWriter struct{dst io.Writer; started bool; zeros int; pending bool; skipped int}
func NewStartWriter(dst io.Writer)*StartWriter{return &StartWriter{dst:dst}}
func(w *StartWriter) Write(p []byte)(int,error){
 if w.dst==nil{return 0,errors.New("missing video sink")}
 out:=make([]byte,0,len(p)+16)
 for _,b:=range p{
  if w.pending{
   w.pending=false
   if !w.started && b&0x80==0 && b&31==7{w.started=true}
   if w.started{out=append(out,0,0,0,1)}
  }
  if b==0{
   if w.zeros==3{if w.started{out=append(out,0)}}else{w.zeros++}
  }else if b==1 && w.zeros>=2{
   w.zeros=0;w.pending=true
  }else{
   if w.started{for i:=0;i<w.zeros;i++{out=append(out,0)};out=append(out,b)}
   w.zeros=0
  }
  if !w.started{w.skipped++;if w.skipped>1<<20{return 0,errors.New("no SPS within initial video limit")}}
 }
 if len(out)>0{n,err:=w.dst.Write(out);if err!=nil{return 0,err};if n!=len(out){return 0,io.ErrShortWrite}}
 return len(p),nil
}
