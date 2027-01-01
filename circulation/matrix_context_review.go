package circulation

import (
 "context"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "regexp"
)

const MatrixContextKind = "ccro.matrix.learning-context.review@1.0.0"
const matrixContextIdentity = "CCRO-27-POSITION-UNIFIED-001"
const matrixContextScope = "COMPLETE_LOCAL_RECORD_NOT_NATIVE_OR_CAUSAL_PARENT"
const matrixContextRequest = "LEARNING_REPAIR_AUDIT_ONLY"

var matrixContextGit = regexp.MustCompile("^[0-9a-f]{40}$")
var matrixContextHash = regexp.MustCompile("^[0-9a-f]{64}$")

type MatrixContextReviewer func(context.Context,string,string,string,map[string]any)(map[string]any,error)
type MatrixLearningReadback func()(any,uint64,error)

func matrixContextSHA(b []byte) string { h:=sha256.Sum256(b); return hex.EncodeToString(h[:]) }
func matrixContextDigest(v any)(string,error){ b,e:=json.Marshal(v); if e!=nil||len(b)>1<<20{return "",errc("MATRIX_CONTEXT_READBACK_BOUND")}; return matrixContextSHA(b),nil }
func isMatrixContext(p map[string]any) bool { d,ok:=p["data"].(map[string]any); return ok&&(d["kind"]==MatrixContextKind||d["kind"]==MatrixFoundationalOrderKind) }
func NewMatrixContextReviewer(pin,identityReview string,readback MatrixLearningReadback)(MatrixContextReviewer,error){
 if !matrixContextGit.MatchString(pin)||!matrixContextHash.MatchString(identityReview)||readback==nil{return nil,errc("MATRIX_CONTEXT_CONFIG_INVALID")}
 return func(ctx context.Context,event,corr,bodySHA string,data map[string]any)(map[string]any,error){
  if ctx==nil||ctx.Err()!=nil||!goodID(event)||!goodID(corr)||!matrixContextHash.MatchString(bodySHA){return nil,errc("MATRIX_CONTEXT_IDENTITY_INVALID")}
  before,stepsBefore,e:=readback(); if e!=nil{return nil,errc("CIRCULATION_UNCONFIRMED")}; beforeSHA,e:=matrixContextDigest(before); if e!=nil{return nil,errc("CIRCULATION_UNCONFIRMED")}
  if !exact(data,"kind","matrix_identity","matrix_identity_review_sha256","matrix_source_pin","prior_local_fruit_id","prior_cycle_id","prior_record_sha256","prior_snapshot_sha256","prior_manifest_scope","matrix_position_receipt_sha256","next_cycle_id","requested_review_kind","pair_ref","pair_repair_plan_sha256"){return nil,errc("MATRIX_CONTEXT_SHAPE_INVALID")}
  clean:=make(map[string]any,len(data)); for k,v:=range data { s,ok:=v.(string); if !ok||len(s)<1||len(s)>128{return nil,errc("MATRIX_CONTEXT_SHAPE_INVALID")}; clean[k]=s }
  if clean["kind"]!=MatrixContextKind||clean["matrix_identity"]!=matrixContextIdentity||clean["matrix_identity_review_sha256"]!=identityReview||clean["matrix_source_pin"]!=pin||clean["prior_manifest_scope"]!=matrixContextScope||clean["requested_review_kind"]!=matrixContextRequest{return nil,errc("MATRIX_CONTEXT_SOURCE_MISMATCH")}
  pairSeed,e:=json.Marshal([]string{matrixContextIdentity,"PRAKRITI_MANIFESTATION","DECLARED_RECIPROCAL_PAIR_REVIEW"}); if e!=nil||clean["pair_ref"]!=matrixContextSHA(pairSeed){return nil,errc("MATRIX_CONTEXT_PAIR_INVALID")}
  for _,k:=range []string{"prior_record_sha256","prior_snapshot_sha256","matrix_position_receipt_sha256","pair_repair_plan_sha256"}{if !matrixContextHash.MatchString(clean[k].(string)){return nil,errc("MATRIX_CONTEXT_HASH_INVALID")}}
  prior,next:=clean["prior_cycle_id"].(string),clean["next_cycle_id"].(string); if !matrixContextHash.MatchString(prior)||!matrixContextHash.MatchString(next)||prior==next{return nil,errc("MATRIX_CONTEXT_CYCLE_INVALID")}
  seed,e:=json.Marshal([]string{matrixContextIdentity,prior}); if e!=nil||clean["prior_local_fruit_id"]!="SANDHI-FRUIT:"+matrixContextSHA(seed){return nil,errc("MATRIX_CONTEXT_FRUIT_INVALID")}
  after,stepsAfter,e:=readback(); if e!=nil||ctx.Err()!=nil{return nil,errc("CIRCULATION_UNCONFIRMED")}; afterSHA,e:=matrixContextDigest(after); if e!=nil||beforeSHA!=afterSHA||stepsBefore!=stepsAfter{return nil,errc("CIRCULATION_UNCONFIRMED")}
  out:=map[string]any{"schema":"ccro.matrix.learning-context.review-receipt@1.0.0","scope":"CCRO_AUTHENTICATED_CONTEXT_ATTESTATION_NOT_INDEPENDENT_FACT_VERIFICATION","status":"SOURCE_ATTESTED_CONTEXT_REVIEWED","origin":"CCRO","target":"N07","event_id":event,"correlation_id":corr,"request_body_sha256":bodySHA,"context":clean,"machine_before_sha256":beforeSHA,"machine_after_sha256":afterSHA,"learning_steps_before":stepsBefore,"learning_steps_after":stepsAfter,"readback_scope":"TWO_LOCAL_OBSERVATIONS_NOT_ATOMIC_GLOBAL_STATE","native_effect":"NOT_EXECUTED","training_authorized":false,"causal_generation_verified":false,"canonical_promotion":false}
  b,e:=json.Marshal(out); if e!=nil||len(b)>4096{return nil,errc("CIRCULATION_UNCONFIRMED")}; out["receipt_sha256"]=matrixContextSHA(b); return out,nil
 },nil
}
