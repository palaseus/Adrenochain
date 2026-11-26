#!/usr/bin/env python3
"""Read an endurance run's retained samples without calling node controls."""
import argparse
import csv
import json
from pathlib import Path


def sample(path):
    first = latest = last_update = None
    with path.open(newline='') as stream:
        for row in csv.DictReader(stream):
            if not row.get('workspace_free_inodes') or not row.get('tip0'):
                continue
            if latest is None or row['tip0'] != latest['tip0']:
                last_update = int(row['mono'])
            first = first or int(row['mono'])
            latest = row
    return first, latest, last_update


def optional_json(path):
    try:
        return json.loads(path.read_text())
    except (FileNotFoundError, json.JSONDecodeError):
        return None


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('run', type=Path)
    parser.add_argument('--seconds', type=int, default=86400)
    args = parser.parse_args()
    first, row, update = sample(args.run / 'metrics.csv')
    if row is None:
        raise SystemExit('No complete metrics sample available')
    elapsed = int(row['mono']) - first
    result = {
        'sample_wall': row['wall'],
        'sampled_span_seconds': elapsed,
        'remaining_seconds_upper_estimate': max(0, args.seconds - elapsed),
        'heights': [int(row[f'height{i}']) for i in range(3)],
        'tips': [row[f'tip{i}'] for i in range(3)],
        'all_sampled_tips_equal': len({row[f'tip{i}'] for i in range(3)}) == 1,
        'work': [row.get(f'work{i}') for i in range(3)],
        'difficulty': [row[f'diff{i}'] for i in range(3)],
        'node0': {key: row[key] for key in ('mempool0', 'outstanding0', 'utxo0', 'goroutine0')},
        'node0_supply_expected_maximum': 5 + int(row['height0']) * 1000000,
        'node0_supply_gap_from_maximum': 5 + int(row['height0']) * 1000000 - int(row['outstanding0']),
        'rss_kib': [int(row[f'rss{i}_kb']) for i in range(3)],
        'combined_rss_kib': sum(int(row[f'rss{i}_kb']) for i in range(3)),
        'cumulative_cpu_ticks_current_processes': [row[f'cpu_ticks{i}'] for i in range(3)],
        'file_descriptors': [row[f'fd{i}'] for i in range(3)],
        'sampled_store_kib': row['dir_kb'],
        'reserve_bytes': {key: row[f'{key}_free_bytes'] for key in ('tmp', 'workspace')},
        'seconds_since_tip_change_at_last_sample': int(row['mono']) - update,
        'workload_summary_when_available': optional_json(args.run / 'tx-summary.json'),
        'exit_record_when_available': optional_json(args.run / 'exit-status.json'),
    }
    print(json.dumps(result, indent=2))


if __name__ == '__main__':
    main()
