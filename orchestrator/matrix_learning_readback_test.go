package orchestrator

import (
 "testing"
 "encoding/json"
 "github.com/divibisoul/Orquestrador-/learning"
)
func TestMatrixLearningReadbackDoesNotApplyEffect(t *testing.T){e,_:=newEngine(t,2);if _,_,err:=e.MatrixLearningReadback();err==nil{t.Fatal("unregistered machine accepted")};m,err:=learning.New(e.neural,e.cortex,nil);if err!=nil{t.Fatal(err)};if err=RegisterLearningOperations(e,m,e.neural);err!=nil{t.Fatal(err)};a,steps,err:=e.MatrixLearningReadback();if err!=nil{t.Fatal(err)};ab,_:=json.Marshal(a);b,stepsAfter,err:=e.MatrixLearningReadback();bb,_:=json.Marshal(b);if err!=nil||steps!=stepsAfter||string(ab)!=string(bb)||m.Snapshot().Experiences!=0{t.Fatal("readback altered native state")}}
