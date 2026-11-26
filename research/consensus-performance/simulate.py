#!/usr/bin/env python3
"""Isolated PoW research. No production imports, networking or chain writes.

Integer exponent retarget is independently implemented. Other algorithms are
explicit mathematical models, not compatible implementations of named chains.
A simulated second is never qualification wall time.
"""
import argparse,bisect,collections,hashlib,json,math,pathlib,random,statistics,time
TARGET=10.0
INITIAL_D=16
HASHRATE=(2**INITIAL_D)/TARGET
SCENARIOS=['stable','growth','up2','up10','up100','down2','down10','down100','outage','dominant_loss','switching','burst','low_persistent']

def retarget(old,actual_ns,expected_ns,min_d=1,max_d=256,factor=4):
    if expected_ns<=0:raise ValueError('nonpositive expected span')
    actual=max(1,actual_ns);low=max(1,expected_ns//factor);high=expected_ns*factor
    actual=max(low,min(high,actual));ratio=max(expected_ns,actual)//min(expected_ns,actual)
    shift=(ratio.bit_length()-1)*(1 if expected_ns>=actual else -1)
    return min(max_d,max(min_d,min(max_d,max(min_d,old))+shift))

def describe(values):
    a=sorted(values)
    if not a:return None
    def q(p):return a[max(0,math.ceil(p*len(a))-1)]
    return dict(n=len(a),min=a[0],median=statistics.median(a),mean=statistics.mean(a),p90=q(.9),p95=q(.95),p99=q(.99),max=a[-1],variance=statistics.pvariance(a))

def schedule(name,shock):
    s=[(0.,1.)]
    if name=='stable':return s
    if name.startswith('up'):return s+[(shock,float(name[2:]))]
    if name.startswith('down'):return s+[(shock,1/float(name[4:]))]
    if name=='dominant_loss':return s+[(shock,.01)]
    if name=='low_persistent':return [(0.,.01)]
    if name=='outage':return s+[(shock,0.),(shock+3600.,1.)]
    if name=='burst':return s+[(shock,100.),(shock+600.,1.)]
    if name=='growth':return s+[(shock+i*600.,1.+i*.18) for i in range(1,51)]
    if name=='switching':return s+[(shock+i*600.,10. if i%2==0 else .1) for i in range(240)]
    raise ValueError(name)

def discover(start,required_hashes,segments,horizon):
    """Exact integrated hazard for a piecewise-constant aggregate Poisson rate."""
    t=start
    while t<horizon:
        index=bisect.bisect_right(segments,(t,float('inf')))-1
        rate=HASHRATE*segments[index][1]
        end=min(horizon,segments[index+1][0] if index+1<len(segments) else horizon)
        capacity=rate*(end-t)
        if rate>0 and required_hashes<=capacity:return t+required_hashes/rate
        required_hashes-=capacity;t=end
    return None

def run(window,factor,seed,scenario,blocks=8192,policy='creation',model='exponent',shock=20480.,horizon=172800.):
    rng=random.Random(seed);clock_rng=random.Random(seed+99173);segments=schedule(scenario,shock)
    t=0.;timestamps=[0];logworks=[float(INITIAL_D)];intervals=[];post=[];expected_intervals=[];time_at=collections.Counter();changes=up=down=0;longest=0.;recovery=None;streak=0;recovery_blocks=0;clamps=0
    right_censored=False;lower_bound=0.;max_log=float(INITIAL_D);same_second=0
    for height in range(1,blocks+1):
        prev=logworks[-1];next_log=prev
        if model in ['exponent','continuous_window'] and height>=window and height%window==0:
            gaps=window-1;actual=max(1,timestamps[-1]-timestamps[-1-gaps]);expected=gaps*10
            if actual<expected/factor or actual>expected*factor:clamps+=1
            if model=='exponent':next_log=float(retarget(int(prev),actual*10**9,expected*10**9,factor=factor))
            else:next_log=max(1.,min(256.,prev+math.log2(expected/max(expected/factor,min(expected*factor,actual)))))
        elif model=='digishield_model' and height>=2:
            gap=timestamps[-1]-timestamps[-2];damped=max(7.5,min(15.,10.+(gap-10.)/8.));next_log=max(1.,min(256.,prev+math.log2(10./damped)))
        elif model=='lwma_model' and height>window:
            gaps=[max(-60.,min(60.,timestamps[i]-timestamps[i-1])) for i in range(len(timestamps)-window,len(timestamps))]
            weighted=max(1.,sum((i+1)*v for i,v in enumerate(gaps))/(window*(window+1)/2))
            avgwork=statistics.mean(2.**v for v in logworks[-window:]);next_log=max(1.,min(256.,math.log2(avgwork*10./weighted)))
        elif model=='asert_model' and height>=2:
            next_log=max(1.,min(256.,INITIAL_D+((height-1)*10.-timestamps[-1])/3600.))
        if next_log!=prev:changes+=1;up+=next_log>prev;down+=next_log<prev
        creation=t+.2 # fixed modeled propagation/build overhead, not a measured native value
        required=-math.log1p(-rng.random())*2.**next_log
        solution=discover(creation,required,segments,horizon)
        if solution is None:
            right_censored=True;lower_bound=max(0.,horizon-t);break
        gap=solution-t;intervals.append(gap);time_at[str(round(next_log,3))]+=gap;longest=max(longest,gap)
        base=solution if policy=='solution_proxy' else creation
        noise=clock_rng.uniform(-2.,2.) if policy=='jitter' else (7200. if policy=='forward' and solution>=shock else (-7200. if policy=='backward' and solution>=shock else 0.))
        stamp=max(timestamps[-1],math.floor(base+noise));same_second+=stamp==timestamps[-1]
        timestamps.append(stamp);logworks.append(next_log);max_log=max(max_log,next_log)
        rate=HASHRATE*segments[bisect.bisect_right(segments,(solution,float('inf')))-1][1]
        expected_interval=(2.**next_log)/rate if rate else None
        if creation>=shock:
            post.append(gap);expected_intervals.append(expected_interval)
            if scenario.startswith(('up','down')) or scenario=='dominant_loss':
                recovery_blocks+=1;streak=streak+1 if expected_interval is not None and 5<=expected_interval<=20 else 0
                if streak>=8 and recovery is None:recovery=dict(seconds=solution-shock,blocks=recovery_blocks,definition='8 consecutive completed post-shock candidates with conditional expected interval in [0.5T,2T]')
        t=solution
    return dict(window=window,factor=factor,seed=seed,scenario=scenario,timestamp_policy=policy,model=model,completed_blocks=len(intervals),elapsed_model_seconds=t,intervals=describe(intervals),post_shock_intervals=describe(post),
        conditional_expected_post=describe([v for v in expected_intervals if v is not None]),difficulty_changes=changes,upward=up,downward=down,max_log2_work=max_log,final_log2_work=logworks[-1],
        longest_completed_stagnation_seconds=longest,right_censored_at_wall_horizon=right_censored,censored_wait_lower_bound_seconds=lower_bound,block_cap_reached=len(intervals)==blocks,
        recovery=recovery,clamped_epochs=clamps,same_second_headers=same_second,time_at_maximum_allowed_exponent_seconds=time_at.get('256.0',0)+time_at.get('256',0),
        complexity='O(window) per block' if model=='lwma_model' else 'O(1) per block with indexed history',horizon_seconds=horizon,shock_seconds=shock)

def validate():
    root=pathlib.Path(__file__).resolve().parents[2];vectors=json.load(open(root/'testdata/protocol/vectors-v1.json'));checked=0
    for row in vectors['cases']:
        if row['kind']=='retarget':
            assert row['factor'] in [2,4]
            assert retarget(row['old'],row['actual_ns'],row['expected_ns'],row['min'],row['max'],int(row['factor']))==row['next'];checked+=1
    rng=random.Random(4001);samples=[rng.expovariate(.1) for _ in range(100000)];mean=statistics.mean(samples);var=statistics.pvariance(samples)
    assert abs(mean-10)<.2 and abs(var-100)<5
    assert run(8,4,17,'stable',blocks=80)==run(8,4,17,'stable',blocks=80)
    assert discover(0,100,[(0.,0.),(20.,1.)],100)>20
    return dict(result='PASS',frozen_retarget_vectors=checked,exponential_samples=100000,sample_mean=mean,sample_variance=var,expected_mean=10.,expected_variance=100.,deterministic_seed_replay=True,outage_integrated_hazard=True)

def main():
    p=argparse.ArgumentParser(description=__doc__);p.add_argument('--output',type=pathlib.Path,required=True);p.add_argument('--blocks',type=int,default=8192);p.add_argument('--seeds',type=int,default=8);a=p.parse_args();a.output.mkdir(parents=True,exist_ok=False)
    validation=validate();(a.output/'validation.json').write_text(json.dumps(validation,indent=2)+'\n');start=time.monotonic();rows=[]
    seeds=[20261125+104729*i for i in range(a.seeds)]
    for window in [2,8,16,32,64,144,2016]:
        for factor in [2,4,16]:
            for scenario in SCENARIOS:
                for seed in seeds:rows.append(run(window,factor,seed,scenario,blocks=a.blocks))
    # Timestamp sensitivity and continuous-work models are separate explorations.
    for policy in ['solution_proxy','jitter','forward','backward']:
        for window in [2,16,64,2016]:
            for scenario in ['stable','down10','up10']:
                for seed in seeds:rows.append(run(window,4,seed,scenario,blocks=a.blocks,policy=policy))
    for model in ['continuous_window','digishield_model','lwma_model','asert_model']:
        for scenario in ['stable','up10','down10','down100','outage','switching']:
            for seed in seeds:rows.append(run(32,4,seed,scenario,blocks=a.blocks,model=model))
    with (a.output/'trials.jsonl').open('w') as f:
        for row in rows:f.write(json.dumps(row,separators=(',',':'))+'\n')
    groups=collections.defaultdict(list)
    for row in rows:groups[(row['model'],row['timestamp_policy'],row['window'],row['factor'],row['scenario'])].append(row)
    aggregate=[]
    for key,values in sorted(groups.items()):
        means=[v['intervals']['mean'] for v in values if v['intervals']];postmeans=[v['post_shock_intervals']['mean'] for v in values if v['post_shock_intervals']]
        aggregate.append(dict(model=key[0],policy=key[1],window=key[2],factor=key[3],scenario=key[4],seeds=len(values),trial_mean_intervals=describe(means),post_trial_means=describe(postmeans),median_trial_p99=statistics.median(v['intervals']['p99'] for v in values if v['intervals']),worst_completed_gap=max(v['longest_completed_stagnation_seconds'] for v in values),censored_trials=sum(v['right_censored_at_wall_horizon'] for v in values),recovered_trials=sum(v['recovery'] is not None for v in values),recovery_seconds=describe([v['recovery']['seconds'] for v in values if v['recovery']]),max_exponent=max(v['max_log2_work'] for v in values)))
    (a.output/'comparison.json').write_text(json.dumps(aggregate,indent=2)+'\n')
    report=dict(result='PASS_RESEARCH_RUN',qualified_native_protocol='UNCHANGED',seeds=seeds,trials=len(rows),blocks_cap_per_trial=a.blocks,wall_runtime_seconds=time.monotonic()-start,validation=validation,
        assumptions=dict(aggregate_hashes_per_second=HASHRATE,initial_exponent=INITIAL_D,target_seconds=10.,fixed_per_block_overhead_seconds=.2,stochastic_model='independent exponential required hashes; piecewise-constant hash rate integrated across shocks/outages',forks=False,signature_validation=False,physical_network=False),
        limitations=['Finite horizons and block caps censor slow/fast profiles; no asymptotic stability claim.','Seed ranges are Monte Carlo variation, not a security bound or a confidence interval for real miners.','Named alternative families are independent float mathematical models, not reference-compatible native code.','No CPU cost, internet topology, fork competition, adversarial hashrate inference or economic security is modeled.','No simulation time counts toward actual endurance qualification.'],source_sha256=hashlib.sha256(pathlib.Path(__file__).read_bytes()).hexdigest())
    (a.output/'run.json').write_text(json.dumps(report,indent=2)+'\n');print(json.dumps(report,indent=2))
if __name__=='__main__':main()
