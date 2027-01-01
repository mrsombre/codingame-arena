#!/usr/bin/env python3
# TryAngle Catch - simple heuristic bot.
# Spawns on owned triangles while the army is small and sends units to the
# free triangles that need the fewest steps.

from collections import deque

house_count = int(input())
for _ in range(house_count):
    input()  # id and position are not used


def distances(start, neighbors):
    dist = [house_count] * house_count
    dist[start] = 0
    queue = deque([start])
    while queue:
        cur = queue.popleft()
        for nxt in neighbors[cur]:
            if dist[nxt] == house_count:
                dist[nxt] = dist[cur] + 1
                queue.append(nxt)
    return dist


while True:
    try:
        input()  # scores are not used
    except EOFError:
        break
    mine = [0] * house_count
    for _ in range(house_count):
        house, units, _opponent = map(int, input().split())
        mine[house] = units
    neighbors = [[] for _ in range(house_count)]
    for _ in range(int(input())):
        a, b = map(int, input().split())
        neighbors[a].append(b)
        neighbors[b].append(a)
    triangles = [tuple(map(int, input().split())) for _ in range(int(input()))]
    for _ in range(int(input())):
        input()

    commands = []
    dist = [distances(h, neighbors) for h in range(house_count)]
    army = sum(mine)
    free = mine[:]
    targets = []
    for a, b, c, owner, can_capture, _opponent_can in triangles:
        if owner == 0:
            if army < house_count:
                commands.append(f'SPAWN {a} {b} {c}')
                army += 1
        elif can_capture:
            targets.append((a, b, c))

    # Give units to the cheapest triangle again and again.
    while sum(free) >= 3 and targets:
        best = None
        for triangle in targets:
            left = free[:]
            cost = 0
            plan = []
            for corner in triangle:
                source = min((h for h in range(house_count) if left[h]), key=lambda h: dist[corner][h])
                left[source] -= 1
                cost += dist[corner][source]
                plan.append((source, corner))
            if best is None or cost < best[0]:
                best = (cost, triangle, plan, left)
        _cost, triangle, plan, free = best
        targets.remove(triangle)
        commands += [f'MOVE {source} {corner} 1' for source, corner in plan if source != corner]

    print(';'.join(commands) or 'WAIT')
