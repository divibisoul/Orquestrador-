//! Only graph planning: no execution engine, shell or network.
use bijux_dag_core::prelude::{lower_graph_to_execution_plan, parse_graph_strict, PlanOptions};
use serde_json::json;
use std::io::{self, Read};

const PIN: &str = "f0f5f56b49f380196918c4c6910b725b2b30ab7d";
fn preflight() -> Result<(), Box<dyn std::error::Error>> {
    let mut raw = String::new();
    io::stdin().take(2_000_001).read_to_string(&mut raw)?;
    if raw.len() > 2_000_000 {
        return Err("graph exceeds byte limit".into());
    }
    let graph = parse_graph_strict(&raw)?;
    let plan = lower_graph_to_execution_plan(
        &graph,
        PlanOptions {
            supported_kinds: ["const".to_string()].into_iter().collect(),
            ..PlanOptions::default()
        },
    )?;
    let nodes: Vec<_> = plan.nodes.iter().map(|n| json!({"id":n.id,"deps":n.deps})).collect();
    println!("{}",json!({
        "source_pin":PIN,"planner_contract":plan.planner_contract_version,
        "graph_fingerprint":plan.graph_fingerprint,"planner_fingerprint":plan.planner_fingerprint,
        "ordering":plan.ordering,"nodes":nodes
    }));
    Ok(())
}

fn main() {
    if let Err(e) = preflight() {
        eprintln!("bijux preflight rejected: {e}");
        std::process::exit(2);
    }
}
