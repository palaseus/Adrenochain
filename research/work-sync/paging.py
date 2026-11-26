"""Transport-independent prototype for bounded, hash-anchored history pages."""
from dataclasses import dataclass
from typing import Protocol

MAX_LOCATORS = 65
MAX_BLOCKS = 64
MAX_PAGE_BYTES = 16 << 20
MAX_BLOCK_BYTES = 8 << 20


@dataclass(frozen=True)
class Point:
    height: int
    block_id: bytes


@dataclass(frozen=True)
class Entry:
    point: Point
    parent: bytes
    payload: bytes


@dataclass(frozen=True)
class Page:
    anchor: Point
    snapshot: Point
    entries: tuple[Entry, ...]


class CanonicalSnapshot(Protocol):
    """Immutable canonical index view. Opening it must not copy the history."""
    @property
    def tip(self) -> Point: ...

    def at(self, height: int) -> Entry: ...


class ValidatingStore(Protocol):
    def has(self, point: Point) -> bool: ...
    def accept(self, entry: Entry) -> None:
        """Validate block identity, parent, proof, transactions and actual work."""
        ...


def locators(tip: Point, ancestor) -> tuple[Point, ...]:
    # Recent samples favor shallow reorganizations; doubling bounds deep searches.
    heights = list(range(tip.height, max(-1, tip.height - 10), -1))
    distance = 16
    while len(heights) < MAX_LOCATORS - 1 and distance < tip.height:
        heights.append(tip.height - distance)
        distance *= 2
    if heights[-1] != 0:
        heights.append(0)
    return tuple(ancestor(height) for height in heights)


def serve(snapshot: CanonicalSnapshot, offered: tuple[Point, ...]) -> Page:
    if not 1 <= len(offered) <= MAX_LOCATORS:
        raise ValueError('locator count')
    tip = snapshot.tip
    anchor = next((point for point in offered if 0 <= point.height <= tip.height
                   and snapshot.at(point.height).point == point), None)
    if anchor is None:
        raise ValueError('no common ancestor')
    entries = []
    used = 0
    for height in range(anchor.height + 1, min(tip.height, anchor.height + MAX_BLOCKS) + 1):
        entry = snapshot.at(height)
        size = len(entry.payload)
        if not 0 < size <= MAX_BLOCK_BYTES:
            raise ValueError('block outside transport size bounds')
        if used + size > MAX_PAGE_BYTES:
            break
        used += size
        entries.append(entry)
    return Page(anchor, tip, tuple(entries))


def receive(store: ValidatingStore, offered: tuple[Point, ...], page: Page) -> Point:
    if page.anchor not in offered or not store.has(page.anchor):
        raise ValueError('unrequested or unknown anchor')
    if page.snapshot.height < page.anchor.height or len(page.entries) > MAX_BLOCKS:
        raise ValueError('page bounds')
    if not page.entries and page.snapshot != page.anchor:
        raise ValueError('page made no progress')
    previous = page.anchor
    used = 0
    # Check structural continuity before passing any entry to the validator.
    for entry in page.entries:
        size = len(entry.payload)
        used += size
        if not 0 < size <= MAX_BLOCK_BYTES or used > MAX_PAGE_BYTES:
            raise ValueError('page byte budget')
        if (entry.parent != previous.block_id or entry.point.height != previous.height + 1
                or entry.point.height > page.snapshot.height):
            raise ValueError('page continuity')
        previous = entry.point
    if previous.height == page.snapshot.height and previous != page.snapshot:
        raise ValueError('page differs from snapshot tip')
    for entry in page.entries:
        store.accept(entry)
    # The adapter persists accepted blocks. Resume using validated ancestry,
    # including side-branch progress. This return value confers no local work.
    return previous
