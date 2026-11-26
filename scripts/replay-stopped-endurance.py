#!/usr/bin/env python3
"""Reconcile the three stopped custom-network stores after a supervised run."""
import argparse
import importlib.util
import json
import re
from pathlib import Path


def read(path):
    return json.loads(path.read_text())


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('run', type=Path)
    parser.add_argument('profile', type=Path)
    args = parser.parse_args()
    try:
        exit_record = read(args.run / 'exit-status.json')
        cleanup = read(args.run / 'cleanup.json')
        supervisor = read(args.profile.parent / 'supervisor-result.json')
    except FileNotFoundError as error:
        raise SystemExit(f'Completion evidence unavailable: {error.filename}') from error
    if (not cleanup['owned_processes_exited'] or exit_record['exit_status'] != 0
            or supervisor['exit_code'] != 0):
        raise SystemExit('The evidence does not establish a successful, stopped run')
    profile = read(args.profile)
    with (args.run / 'run.log').open() as log:
        elapsed = [int(match[1]) for line in log
                   if (match := re.match(r'^STEADY_END .* STEADY_ELAPSED (\d+)s$', line))]
    if len(elapsed) != 1 or elapsed[0] < profile['seconds']:
        raise SystemExit('The steady-window evidence is missing or below the declared duration')

    path = Path(__file__).with_name('analyze-endurance.py')
    spec = importlib.util.spec_from_file_location('endurance', path)
    analyzer = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(analyzer)
    reference = None
    for node in range(3):
        state, money, _, transactions, _, _ = analyzer.replay(args.run / f'n{node}', profile['network'])
        diagnostic = read(args.run / f'final-node{node}.json')
        for field, value in state.items():
            analyzer.check(diagnostic[field] == value, f'node {node} diagnostic disagrees: {field}')
        analyzer.check(not diagnostic['mempool'], f'node {node} retains pending transactions')
        if reference is None:
            reference = state
        analyzer.check(reference == state, f'node {node} persisted state disagrees')

    summary = read(args.run / 'tx-summary.json')
    accepted = set(summary['accepted_txs'])
    analyzer.check(len(accepted) == summary['unique_accepted'], 'duplicate or missing accepted IDs')
    analyzer.check(len(accepted.intersection(transactions)) == summary['confirmed'], 'canonical workload count')
    analyzer.check(summary['steady_confirmed'] >= profile['min_steady_confirmed'], 'steady transaction minimum')
    lifecycle = read(args.run / 'lifecycle-result.json')
    analyzer.check(lifecycle['all_attributed'] and lifecycle['accepted'] == len(accepted), 'lifecycle accounting')
    first = read(args.run / 'conflict0.json')['tx']
    second = read(args.run / 'conflict2.json')['tx']
    analyzer.check((first in transactions) != (second in transactions), 'conflict scenario')
    print(json.dumps(dict(scope='all three persisted stores and final diagnostics',
                          result='PASS', steady_seconds=elapsed[0], height=reference['height'], tip=reference['tip'],
                          work=reference['work'], digest=reference['state_digest'],
                          monetary=money, workload_final_canonical=summary['confirmed']), indent=2))


if __name__ == '__main__':
    main()
