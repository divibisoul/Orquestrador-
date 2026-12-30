// Host-side execution of exact pinned CUDA-Oxide native geometry/index helpers.
mod native_launch;
mod native_tiling;
use std::env;
fn main(){
 let a:Vec<String>=env::args().collect();
 if a.len()!=4 {std::process::exit(2);}
 let rows:usize=a[1].parse().unwrap_or(0);let cols:usize=a[2].parse().unwrap_or(0);let mode=&a[3];
 if rows==0||cols==0||rows>64||cols>64||rows%native_tiling::TILE_SIZE!=0||cols%native_tiling::TILE_SIZE!=0||!["k","mn"].contains(&mode.as_str()){std::process::exit(2);}
 let count=rows*cols;
 let config=native_launch::LaunchConfig::for_num_elems(count as u32);
 let mut indexes=Vec::with_capacity(count);
 for r in 0..rows {for c in 0..cols {
  indexes.push(if mode=="k"{native_tiling::k_major_index(r,c,rows,cols)}else{native_tiling::mn_major_index(r,c,rows,cols)});
 }}
 let permutation=indexes.iter().map(|n|n.to_string()).collect::<Vec<String>>().join(",");
 println!("{{\"source_pin\":\"1ad9bfc5241322ceeccb3f9182f2a188a648bd08\",\"native_engine\":\"cuda-oxide.LaunchConfig.for_num_elems+tiling_index\",\"rows\":{},\"cols\":{},\"layout\":\"{}\",\"grid_x\":{},\"block_x\":{},\"shared_mem_bytes\":{},\"permutation\":[{}],\"gpu_launched\":false}}",rows,cols,mode,config.grid_dim.0,config.block_dim.0,config.shared_mem_bytes,permutation);
}
