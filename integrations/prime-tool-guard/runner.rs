mod validation;
use serde_json::{Value,json};
use std::io::{Read,stdin};
fn run(input: &Value) -> Result<Value,()> {
    if input.as_object().map(|o|o.len())!=Some(2) || input["capability"]!="mesh.supergpu.execute@1.0.0" {return Err(())}
    let schema=json!({"type":"object","properties":{"operation":{"type":"string","const":"square"},"values":{"type":"array","items":{"type":"number","minimum":-1000000,"maximum":1000000}},"require_accelerator":{"type":"boolean","const":false}},"required":["operation","values","require_accelerator"],"additionalProperties":false});
    let args=validation::validate_tool_arguments("mesh.supergpu.execute",&schema,&input["arguments"]).map_err(|_|())?;
    let values=args["values"].as_array().ok_or(())?;
    if values.is_empty()||values.len()>64{return Err(())}
    Ok(json!({"canonical_arguments":args,"execution_authorized":false,"native_tool_validation":true}))
}
fn main(){
    let mut raw=Vec::new();
    let value=stdin().take(16385).read_to_end(&mut raw).ok().filter(|_|raw.len()<=16384).and_then(|_|serde_json::from_slice(&raw).ok()).and_then(|v|run(&v).ok());
    match value{Some(v)=>println!("{v}"),None=>{println!("{{\"error\":\"PRIME_TOOL_ARGUMENTS_INVALID\"}}");std::process::exit(2)}}
}
#[cfg(test)]
mod tests{
use super::*;
#[test]fn validates_bounded_cpu_and_native_boolean_coercion(){let output=run(&json!({"capability":"mesh.supergpu.execute@1.0.0","arguments":{"operation":"square","values":[2,3],"require_accelerator":"false"}})).unwrap();assert_eq!(output["canonical_arguments"]["require_accelerator"],false);assert_eq!(output["execution_authorized"],false);}
#[test]fn rejects_authority_and_unknown_operation(){for args in [json!({"operation":"square","values":[2],"require_accelerator":true}),json!({"operation":"not-square","values":[2],"require_accelerator":false}),json!({"operation":"square","values":[2],"require_accelerator":false,"authorization":"yes"}),json!({"operation":"square","values":[],"require_accelerator":false})]{assert!(run(&json!({"capability":"mesh.supergpu.execute@1.0.0","arguments":args})).is_err());}}
#[test]fn native_array_strings_are_not_coerced(){assert!(run(&json!({"capability":"mesh.supergpu.execute@1.0.0","arguments":{"operation":"square","values":["2"],"require_accelerator":false}})).is_err());}
}
