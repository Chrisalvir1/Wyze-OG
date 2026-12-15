package stream

import (
 "bytes"
 "errors"
)

type PrepareStats struct {
 LeadingBytes int
 Expanded int
 SPS int
 PPS int
 IDR int
}

// PrepareAnnexB is for bounded offline sample probing. It drops the prefix
// before the first candidate SPS and normalizes 3-byte start codes to 4.
// NAL payload bytes are retained verbatim. This is not a vendor frame parser:
// it cannot identify or remove metadata embedded between NAL units.
func PrepareAnnexB(raw []byte)([]byte,PrepareStats,error){
 var stats PrepareStats
 if len(raw)>64<<20{return nil,stats,errors.New("sample too large")}
 first:=-1
 for i:=0;i<len(raw);{
  n:=prefix(raw[i:])
  if n==0{i++;continue}
  j:=i+n
  if j<len(raw) && raw[j]&0x80==0 && raw[j]&31==7{
   first=i
   break
  }
  i=j
 }
 if first<0{return nil,stats,errors.New("no candidate H264 SPS found")}
 stats.LeadingBytes=first
 var out bytes.Buffer
 out.Grow(len(raw)-first)
 for i:=first;i<len(raw);{
  n:=prefix(raw[i:])
  if n==0{out.WriteByte(raw[i]);i++;continue}
  if n==3{stats.Expanded++}
  out.WriteString("\x00\x00\x00\x01")
  i+=n
  if i<len(raw) && raw[i]&0x80==0{
   switch raw[i]&31{case 7:stats.SPS++;case 8:stats.PPS++;case 5:stats.IDR++}
  }
 }
 if stats.PPS==0 || stats.IDR==0{return nil,stats,errors.New("sample missing candidate PPS or IDR")}
 return out.Bytes(),stats,nil
}
