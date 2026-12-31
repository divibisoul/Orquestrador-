package circulation

import (
 "context"
 "encoding/json"
)

const MatrixFoundationalOrderKind = "ccro.soul.foundational-order.review@1.0.0"

// NewMatrixReviewerWithAbsorption keeps the old review intact. The new mode
// is a bounded review of authenticated source commitments, not a permit or
// independent proof of the historical source Sandhis.
func NewMatrixReviewerWithAbsorption(pin, identityReview, order, sourceContext, relationPlan string, readback MatrixLearningReadback) (MatrixContextReviewer,error) {
 legacy,e:=NewMatrixContextReviewer(pin,identityReview,readback)
 if e!=nil{return nil,e}
 for _,v:=range []string{order,sourceContext,relationPlan}{if !matrixContextHash.MatchString(v){return nil,errc("MATRIX_ORDER_CONFIG_INVALID")}}
 return func(ctx context.Context,event,corr,bodySHA string,data map[string]any)(map[string]any,error){
  if data["kind"]!=MatrixFoundationalOrderKind{return legacy(ctx,event,corr,bodySHA,data)}
  if ctx==nil||ctx.Err()!=nil||!goodID(event)||!goodID(corr)||!matrixContextHash.MatchString(bodySHA){return nil,errc("MATRIX_ORDER_IDENTITY_INVALID")}
  if !exact(data,"kind","source","target","matrix_identity","machine_identity","order_sha256","intent_receipt_sha256","source_context","source_context_sha256","relation_plan_sha256"){return nil,errc("MATRIX_ORDER_SHAPE_INVALID")}
  rootSeed,_:=json.Marshal([]string{matrixContextIdentity,"PRAKRITI_MANIFESTATION","DECLARED_RECIPROCAL_PAIR_REVIEW"})
  root:=matrixContextSHA(rootSeed)
  if data["source"]!=root||data["target"]!="N07"||data["matrix_identity"]!=matrixContextIdentity||data["machine_identity"]!="PRAKRITI_MANIFESTATION"||data["order_sha256"]!=order{return nil,errc("MATRIX_ORDER_ROLE_INVALID")}
  intent:=map[string]any{"scope":"STRUCTURAL_REVIEW_INTENT_ONLY","kind":"CONSTITUTIONAL_REVIEW","source":root,"target":"N07","order_sha256":order,"order_valid":true,"action_authorized":false,"inheritance_verified":false,"canonical_promotion":false}
  raw,_:=json.Marshal(intent)
  if data["intent_receipt_sha256"]!=matrixContextSHA(raw){return nil,errc("MATRIX_ORDER_INTENT_INVALID")}
  sc,ok:=data["source_context"].(map[string]any)
  if !ok||!exact(sc,"review_sha256","source_fruits")||data["source_context_sha256"]!=sourceContext||data["relation_plan_sha256"]!=relationPlan{return nil,errc("MATRIX_ABSORPTION_SOURCE_INVALID")}
  reviewSHA,ok:=sc["review_sha256"].(string);if !ok||!matrixContextHash.MatchString(reviewSHA){return nil,errc("MATRIX_ABSORPTION_SOURCE_INVALID")}
  fruits,ok:=sc["source_fruits"].([]any);if !ok||len(fruits)!=2{return nil,errc("MATRIX_ABSORPTION_DUAL_REQUIRED")}
  identities:=[]string{"SANDHI-DATA","SANDHI-COMPUTER-SCIENCE-CANDIDATE"}
  ids:=[][]string{{"DF-F04","DF-P04","DF-L08","DF-R10"},{"DF-F02","DF-P09","DF-L14","DF-R03"}}
  kinds:=[]string{"FOUNDATION","PRINCIPLE","LAW","RULE"}
  seen:=map[string]bool{}
  for i,item:=range fruits {
   f,ok:=item.(map[string]any);if !ok||!exact(f,"identity","fruit_id","record_sha256","typed_refs")||f["identity"]!=identities[i]{return nil,errc("MATRIX_ABSORPTION_DUAL_REQUIRED")}
   fid,ok:=f["fruit_id"].(string);rs,rok:=f["record_sha256"].(string)
   if !ok||!rok||len(fid)!=77||fid[:13]!="SANDHI-FRUIT:"||!matrixContextHash.MatchString(fid[13:])||!matrixContextHash.MatchString(rs)||seen[fid]{return nil,errc("MATRIX_ABSORPTION_FRUIT_INVALID")}
   seen[fid]=true
   refs,ok:=f["typed_refs"].([]any);if !ok||len(refs)!=4{return nil,errc("MATRIX_ABSORPTION_FPLR_INVALID")}
   for j,item:=range refs {
    row,ok:=item.(map[string]any);if !ok||!exact(row,"id","kind","sha256")||row["id"]!=ids[i][j]||row["kind"]!=kinds[j]{return nil,errc("MATRIX_ABSORPTION_FPLR_INVALID")}
    h,ok:=row["sha256"].(string);if !ok||!matrixContextHash.MatchString(h){return nil,errc("MATRIX_ABSORPTION_FPLR_INVALID")}
   }
  }
  raw,err:=json.Marshal(sc);if err!=nil||len(raw)>4096||matrixContextSHA(raw)!=sourceContext{return nil,errc("MATRIX_ABSORPTION_SOURCE_DIGEST")}
  before,stepsBefore,e:=readback();if e!=nil{return nil,errc("CIRCULATION_UNCONFIRMED")}
  beforeSHA,e:=matrixContextDigest(before);if e!=nil{return nil,errc("CIRCULATION_UNCONFIRMED")}
  after,stepsAfter,e:=readback();if e!=nil||ctx.Err()!=nil{return nil,errc("CIRCULATION_UNCONFIRMED")}
  afterSHA,e:=matrixContextDigest(after);if e!=nil||beforeSHA!=afterSHA||stepsBefore!=stepsAfter{return nil,errc("CIRCULATION_UNCONFIRMED")}
  out:=map[string]any{"schema":"ccro.soul.foundational-order.review-receipt@1.0.0","scope":"SOURCE_ATTESTED_DUAL_REVIEW_NOT_INDEPENDENT_HERITAGE","status":"ROOT_ORDER_AND_SOURCE_CONTEXT_REVIEWED","origin":"CCRO","target":"N07","event_id":event,"correlation_id":corr,"request_body_sha256":bodySHA,"root_pair_ref":root,"order_sha256":order,"source_context_sha256":sourceContext,"relation_plan_sha256":relationPlan,"source_review_sha256":reviewSHA,"machine_before_sha256":beforeSHA,"machine_after_sha256":afterSHA,"learning_steps_before":stepsBefore,"learning_steps_after":stepsAfter,"preventive_mechanism":"ROLE_AND_SOURCE_CONTEXT_GATE_CHECKED","generative_mechanism":"ROOT_ABSORPTION_CONTEXT_REVIEW_RECEIPT","native_learning_effect":"NOT_EXECUTED","training_authorized":false,"herdada":false,"canonical_promotion":false}
  raw,e=json.Marshal(out);if e!=nil||len(raw)>4096{return nil,errc("CIRCULATION_UNCONFIRMED")};out["receipt_sha256"]=matrixContextSHA(raw);return out,nil
 },nil
}
