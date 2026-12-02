from collections import Counter
from pathlib import Path

INPUT_PATH = Path("src/2026/day02/input.txt")
input_string = INPUT_PATH.read_text(encoding="utf-8")

tape_str = "roygbv"
tape = []
tape_dict = {}

for i, char in enumerate(tape_str):
    tape.append(char)
    tape_dict[str(char)] = i

print(tape)


def distance(tape, tape_dict, start, end):
    start_idx = tape_dict[start]
    dist = 0
    tape_len = len(tape)
    # print(f"{start}({start_idx})->{end}({tape_dict[end]})")

    if start == end:
        return tape_len

    for i in range(start_idx, start_idx + tape_len):
        idx = i % tape_len

        if tape[idx] == end:
            break
        dist += 1
    return dist


def get_instruction_dist(instructions):
    total = distance(tape, tape_dict, "r", instructions[0])

    for i in range(len(instructions) - 1):
        start_letter = instructions[i]
        end_letter = instructions[i + 1]
        d = distance(tape, tape_dict, start_letter, end_letter)
        total += d
    return total


instructions = input_string
total_distance = get_instruction_dist(instructions)
print("total distance part a:", total_distance)

# part b:


def optimal_instructions(tape, tape_dict, start_letter):
    start_idx = tape_dict[start_letter]
    t_length = len(tape)

    for i in range(t_length):
        idx = (start_idx - i) % t_length
        yield tape[idx]


instr_counts = Counter(instructions)

current_station = "r"
dist_total = 0
while instr_counts.total() > 0:
    for station_letter in optimal_instructions(tape, tape_dict, current_station):
        if station_letter in instr_counts and instr_counts[station_letter] > 0:
            dist_total += distance(tape, tape_dict, current_station, station_letter)
            instr_counts[station_letter] -= 1
            current_station = station_letter
            break
print(dist_total)
