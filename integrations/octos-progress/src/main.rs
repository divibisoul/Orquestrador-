#[path = "../../external/octos/crates/octos-agent/src/loop_detect.rs"]
mod original;
use original::LoopDetector;
use serde_json::{Value,json};
use std::io::{Read,stdin};

fn main() -> Result<(), Box<dyn std::error::Error>> {
 let mut raw=String::new();
 stdin().take(32769).read_to_string(&mut raw)?;
 if raw.len()>32768{return Err("input exceeds bound".into())}
 let value:Value=serde_json::from_str(&raw)?;
 let rows=value.as_array().ok_or("expected array")?;
 if rows.is_empty()||rows.len()>64{return Err("invalid count".into())}
 let mut detector=LoopDetector::new(64);
 let mut hints=Vec::new();
 for row in rows {
  let name=row.get("tool").and_then(Value::as_str).ok_or("missing tool")?;
  let args=row.get("args").and_then(Value::as_str).ok_or("missing args hash")?;
  let result=row.get("result").and_then(Value::as_str).ok_or("missing result hash")?;
  if name.len()>128||[args,result].iter().any(|h|h.len()!=64||!h.bytes().all(|b|b.is_ascii_hexdigit())){return Err("invalid projection".into())}
  hints.push(detector.record_result(name,&json!(args),result).is_some());
 }
 println!("{}",json!({"source_pin":"26a916be14dee49bcc48fbc048947d018c7de6ba","hints":hints}));
 Ok(())
}
