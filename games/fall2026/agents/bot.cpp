// TryAngle Catch - simple heuristic bot.
// Attacks groups of opponent units next to owned triangles, spawns while the
// army is small and sends units to the triangles that need the fewest steps.

#include <algorithm>
#include <iostream>
#include <queue>
#include <string>
#include <vector>

using namespace std;

struct Triangle {
    int corner[3];
    int owner, canCapture, opponentCanCapture;
};

int main() {
    int houseCount;
    cin >> houseCount;
    for (int i = 0, id, x, y; i < houseCount; i++) cin >> id >> x >> y;

    int myScore, opponentScore;
    while (cin >> myScore >> opponentScore) {
        vector<int> mine(houseCount), theirs(houseCount);
        for (int i = 0; i < houseCount; i++) {
            int id;
            cin >> id;
            cin >> mine[id] >> theirs[id];
        }
        int count;
        cin >> count;
        vector<vector<int>> neighbors(houseCount);
        for (int i = 0, a, b; i < count; i++) {
            cin >> a >> b;
            neighbors[a].push_back(b);
            neighbors[b].push_back(a);
        }
        cin >> count;
        vector<Triangle> triangles(count);
        for (auto& t : triangles)
            cin >> t.corner[0] >> t.corner[1] >> t.corner[2] >> t.owner >> t.canCapture >> t.opponentCanCapture;
        cin >> count;
        for (int i = 0, a, b; i < count; i++) cin >> a >> b;

        vector<vector<int>> dist(houseCount, vector<int>(houseCount, houseCount));
        for (int start = 0; start < houseCount; start++) {
            queue<int> q;
            q.push(start);
            dist[start][start] = 0;
            while (!q.empty()) {
                int cur = q.front();
                q.pop();
                for (int next : neighbors[cur])
                    if (dist[start][next] == houseCount) {
                        dist[start][next] = dist[start][cur] + 1;
                        q.push(next);
                    }
            }
        }

        string out;
        auto add = [&](const string& command) { out += (out.empty() ? "" : ";") + command; };
        auto name = [](const Triangle& t) {
            return to_string(t.corner[0]) + " " + to_string(t.corner[1]) + " " + to_string(t.corner[2]);
        };

        vector<int> available = mine;
        int army = 0;
        for (int units : mine) army += units;
        vector<Triangle> targets;
        for (auto& t : triangles) {
            if (t.owner != 0) {
                if (t.canCapture) targets.push_back(t);
                continue;
            }
            int victim = -1;
            bool canPay = true;
            for (int c : t.corner) {
                canPay &= available[c] > 0;
                for (int n : neighbors[c])
                    if (victim < 0 || theirs[n] > theirs[victim]) victim = n;
            }
            if (canPay && victim >= 0 && theirs[victim] >= 4) {
                add("ATTACK " + name(t) + " " + to_string(victim));
                for (int c : t.corner) available[c]--;
                theirs[victim] = 0;
            } else if (army < 2 * houseCount) {
                add("SPAWN " + name(t));
                army++;
            }
        }

        // Each corner needs one unit more than the opponent has there.
        while (!targets.empty()) {
            int bestCost = 1 << 30;
            size_t bestTarget = 0;
            vector<int> bestLeft;
            vector<pair<int, int>> bestPlan;
            for (size_t i = 0; i < targets.size(); i++) {
                vector<int> left = available;
                vector<pair<int, int>> plan;
                int cost = 0;
                for (int c : targets[i].corner)
                    for (int need = theirs[c] + 1; need > 0 && cost < bestCost; need--) {
                        int source = -1;
                        for (int h = 0; h < houseCount; h++)
                            if (left[h] > 0 && (source < 0 || dist[c][h] < dist[c][source])) source = h;
                        if (source < 0) {
                            cost = 1 << 30;
                            break;
                        }
                        left[source]--;
                        cost += 1 + dist[c][source];
                        plan.push_back({source, c});
                    }
                if (cost < bestCost) {
                    bestCost = cost;
                    bestTarget = i;
                    bestLeft = left;
                    bestPlan = plan;
                }
            }
            if (bestCost == 1 << 30) break;
            available = bestLeft;
            targets.erase(targets.begin() + bestTarget);
            for (auto& [source, corner] : bestPlan)
                if (source != corner) add("MOVE " + to_string(source) + " " + to_string(corner) + " 1");
        }

        cout << (out.empty() ? "WAIT" : out) << endl;
    }
}
