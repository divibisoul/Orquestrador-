package circulation

import(
 "context"
 "encoding/base64"
 "encoding/json"
 "testing"
 "time"
)
func TestTaggedCausalOwnerAdmission(t *testing.T){
 now:=time.Now()
 key1:="causal-fixture-N01-xxxxxxxxxxxxxxxxxxxxxxxx"
 key2:="causal-fixture-N02-xxxxxxxxxxxxxxxxxxxxxxxx"
 a:=NewReceiver(key1,func()time.Time{return now});defer a.Close()
 b:=NewOriginReceiver(key2,"N02",func()time.Time{return now});defer b.Close()
 root:=func(id,origin string,issued time.Time)map[string]any{return map[string]any{"schema":causalDomain,"root_event_id":id,"root_origin":origin,"issued_at_ms":issued.UnixMilli(),"path":[]string{origin},"hop":0,"remaining_hops":8,"parent_event_id":nil}}
 send:=func(r *Receiver,key,origin,id string,chain map[string]any)(map[string]any,error){
  corr:="causal-"+id;data:=map[string]any{"value":1};if chain!=nil{data[causalTag]=chain}
  p:=map[string]any{"origin":origin,"target":"N07","eventId":id,"correlationId":corr,"type":"soul.observation","data":data}
  raw,_:=json.Marshal(p);b64:=base64.StdEncoding.EncodeToString(raw)
  result,err:=r.Receive(context.Background(),Event,corr,map[string]any{"origin":origin,"target":"N07","body_b64":b64,"originProof":originProof(key,origin,"N07","",Event,corr,b64)})
  if err!=nil{return nil,err}
  encoded:=result["receipt_b64"].(string)
  if result["consumerProof"]!=originProof(key,origin,"N07","/receipt",Event,corr,encoded){t.Fatal("receipt auth")}
  decoded,_:=base64.StdEncoding.DecodeString(encoded);var out map[string]any;json.Unmarshal(decoded,&out);return out,nil
 }
 first:=root("root-n07-chain","N01",now)
 if v,e:=send(a,key1,"N01","root-n07-chain",first);e!=nil||v["state"]!="CONSUMED"{t.Fatalf("root %v %v",v,e)}
 duplicate:=root("root-n07-chain","N01",now);duplicate["path"]=[]string{"N01","N02"};duplicate["hop"]=1;duplicate["remaining_hops"]=7;duplicate["parent_event_id"]="root-n07-chain"
 if _,e:=send(b,key2,"N02","fresh-wire-id",duplicate);e==nil||e.Error()!="CAUSAL_CHAIN_ROOT_DUPLICATE"{t.Fatalf("root duplicate %v",e)}
 loop:=root("root-n07-back","N07",now);loop["path"]=[]string{"N07","N01"};loop["hop"]=1;loop["remaining_hops"]=7;loop["parent_event_id"]="root-n07-back"
 if _,e:=send(a,key1,"N01","fresh-loop-wire",loop);e==nil||e.Error()!="CAUSAL_CHAIN_REVISIT"{t.Fatalf("return %v",e)}
 if _,e:=send(a,key1,"N01","expired-root",root("expired-root","N01",now.Add(-31*time.Second)));e==nil||e.Error()!="CAUSAL_CHAIN_EXPIRED"{t.Fatalf("expired %v",e)}
 if v,e:=send(b,key2,"N02","legacy-no-tag",nil);e!=nil||v["state"]!="CONSUMED"{t.Fatalf("legacy %v %v",v,e)}
 if v,e:=send(b,key2,"N02","new-root-other",root("new-root-other","N02",now));e!=nil||v["state"]!="CONSUMED"{t.Fatalf("independent %v %v",v,e)}
 t.Log("ACTUAL_N07_TAGGED_CAUSAL_ADMISSION signedRoot=true renewedIdDuplicateRootRejected=true visitedReturnRejected=true expiredRejected=true legacyPreserved=true globalDistributedProof=false persisted=false")
}
