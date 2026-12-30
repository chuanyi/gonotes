from dataclasses import dataclass


@dataclass
class Stop:
    place: str
    sound: str
    seconds: int


route = [
    Stop("Pier 7", "Mooring chain", 12),
    Stop("Ferry", "First horn", 24),
    Stop("Old market", "Bicycle bells", 18),
]


def cues(stops: list[Stop]):
    """Build a timeline for a morning sound walk."""
    elapsed = 0
    for stop in stops:
        yield elapsed, stop.sound
        elapsed += stop.seconds


for start, sound in cues(route):
    print(f"{start:02d}s  {sound}")
