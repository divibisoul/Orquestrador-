package circulation

import (
 "sync"
 "time"
)

const causalTag="soul_causal_chain_v1"
const causalDomain="soul.causal-chain/1"
const causalTTL=30*time.Second
const causalMaxHops=8
const causalMaxRoots=4096
var causalOwners=map[string]bool{"N01":true,"N02":true,"N03":true,"N04":true,"N05":true,"N06":true,"N07":true,"SARA":true,"CCRO":true,"JEV":true}

type causalClaim struct{rootOrigin,rootID string; issued time.Time}

func validateCausalObservation(data map[string]any,eventID,origin,target string,now time.Time)(*causalClaim,error){
 raw,present:=data[causalTag];if !present{return nil,nil}
 x,ok:=raw.(map[string]any)
 if !ok||!exact(x,"schema","root_event_id","root_origin","issued_at_ms","path","hop","remaining_hops","parent_event_id")||x["schema"]!=causalDomain{return nil,errc("CAUSAL_CHAIN_SHAPE")}
 root,rok:=x["root_origin"].(string);rid,iok:=x["root_event_id"].(string);ms,mok:=x["issued_at_ms"].(float64);path,pok:=x["path"].([]any)
 if !rok||!causalOwners[root]||!iok||!goodID(rid)||!mok||ms<0||ms>9007199254740991||float64(int64(ms))!=ms||!pok||len(path)<1||len(path)>causalMaxHops||!causalOwners[target]{return nil,errc("CAUSAL_CHAIN_SHAPE")}
 visited:=map[string]bool{}
 for _,item:=range path{owner,ok:=item.(string);if !ok||!causalOwners[owner]||visited[owner]{return nil,errc("CAUSAL_CHAIN_SHAPE")};visited[owner]=true}
 if path[0]!=root||path[len(path)-1]!=origin{return nil,errc("CAUSAL_CHAIN_SHAPE")}
 hop:=len(path)-1
 if x["hop"]!=float64(hop)||x["remaining_hops"]!=float64(causalMaxHops-hop)||hop>=causalMaxHops{return nil,errc("CAUSAL_CHAIN_BUDGET")}
 issued:=time.UnixMilli(int64(ms));if issued.After(now.Add(time.Second))||now.Sub(issued)>=causalTTL{return nil,errc("CAUSAL_CHAIN_EXPIRED")}
 if visited[target]{return nil,errc("CAUSAL_CHAIN_REVISIT")}
 if hop==0{if x["parent_event_id"]!=nil||rid!=eventID{return nil,errc("CAUSAL_CHAIN_PARENT")}}else if !goodID(x["parent_event_id"])||x["parent_event_id"]==eventID||rid==eventID{return nil,errc("CAUSAL_CHAIN_PARENT")}
 return &causalClaim{root,rid,issued},nil
}

// Owner-local process ledger shared by all origin receiver workers.
// This is not a durable replay ledger; legacy untagged events remain unchanged.
type causalLedger struct{ mu sync.Mutex; seen map[string]time.Time }
func(l *causalLedger) admit(c *causalClaim,now time.Time)error{
 if c==nil{return nil}
 l.mu.Lock();defer l.mu.Unlock()
 if l.seen==nil{l.seen=map[string]time.Time{}}
 for k,t:=range l.seen{if !now.Before(t){delete(l.seen,k)}}
 k:=c.rootOrigin+"\n"+c.rootID
 if _,ok:=l.seen[k];ok{return errc("CAUSAL_CHAIN_ROOT_DUPLICATE")}
 if len(l.seen)>=causalMaxRoots{return errc("CAUSAL_CHAIN_CAPACITY")}
 l.seen[k]=c.issued.Add(causalTTL);return nil
}
var n07CausalLedger causalLedger
