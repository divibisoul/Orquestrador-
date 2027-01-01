package circulation

import (
 "context"
 "encoding/json"
 "strings"
 "testing"
)

func TestMatrixAbsorptionReviewRejectsInversionAndSourceDrift(t *testing.T){
 h:=strings.Repeat("a",64); pin:=strings.Repeat("b",40)
 rootSeed,_:=json.Marshal([]string{matrixContextIdentity,"PRAKRITI_MANIFESTATION","DECLARED_RECIPROCAL_PAIR_REVIEW"})
 root:=matrixContextSHA(rootSeed)
 intent:=map[string]any{"scope":"STRUCTURAL_REVIEW_INTENT_ONLY","kind":"CONSTITUTIONAL_REVIEW","source":root,"target":"N07","order_sha256":h,"order_valid":true,"action_authorized":false,"inheritance_verified":false,"canonical_promotion":false}
 b,_:=json.Marshal(intent)
 kinds:=[]string{"FOUNDATION","PRINCIPLE","LAW","RULE"}
 ids:=[][]string{{"DF-F04","DF-P04","DF-L08","DF-R10"},{"DF-F02","DF-P09","DF-L14","DF-R03"}}
 fruits:=[]any{}
 for i,id:=range []string{"SANDHI-DATA","SANDHI-COMPUTER-SCIENCE-CANDIDATE"}{
  refs:=[]any{};for j,k:=range kinds{refs=append(refs,map[string]any{"id":ids[i][j],"kind":k,"sha256":h})}
  fruits=append(fruits,map[string]any{"identity":id,"fruit_id":"SANDHI-FRUIT:"+strings.Repeat(string(rune('1'+i)),64),"record_sha256":h,"typed_refs":refs})
 }
 sc:=map[string]any{"review_sha256":h,"source_fruits":fruits};r,_:=json.Marshal(sc);sd:=matrixContextSHA(r)
 data:=map[string]any{"kind":MatrixFoundationalOrderKind,"source":root,"target":"N07","matrix_identity":matrixContextIdentity,"machine_identity":"PRAKRITI_MANIFESTATION","order_sha256":h,"intent_receipt_sha256":matrixContextSHA(b),"source_context":sc,"source_context_sha256":sd,"relation_plan_sha256":h}
 reads:=0; review,e:=NewMatrixReviewerWithAbsorption(pin,h,h,sd,h,func()(any,uint64,error){reads++;return map[string]any{"state":"stable"},0,nil})
 if e!=nil{t.Fatal(e)}
 good,e:=review(context.Background(),"event","corr",h,data)
 if e!=nil||good["herdada"]!=false||good["training_authorized"]!=false||reads!=2{t.Fatalf("unexpected review: %v %v",good,e)}
 for _,change:=range []struct{k string;v any}{{"source","SARA"},{"source","N07"},{"machine_identity","N07"},{"source_context_sha256",h},{"order_sha256",strings.Repeat("0",64)}}{
  bad:=map[string]any{};for k,v:=range data{bad[k]=v};bad[change.k]=change.v
  if _,e=review(context.Background(),"event","corr",h,bad);e==nil{t.Fatalf("accepted inversion %s",change.k)}
 }
 if reads!=2{t.Fatal("rejected input reached readback")}
}
