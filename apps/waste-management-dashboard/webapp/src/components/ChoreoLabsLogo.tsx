// Copyright (c) 2026 WSO2 LLC. (https://www.wso2.com).
//
// WSO2 LLC. licenses this file to you under the Apache License,
// Version 2.0 (the "License"); you may not use this file except
// in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing,
// software distributed under the License is distributed on an
// "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
// KIND, either express or implied.  See the License for the
// specific language governing permissions and limitations
// under the License.

// Choreo Labs mark: nine ellipses forming a "C", as [cx, cy, rx, ry].
const MARK_ELLIPSES: ReadonlyArray<readonly [number, number, number, number]> = [
  [1207.5, 397.5, 245.5, 42.5],
  [1485.0, 590.0, 225.0, 89.0],
  [1624.5, 845.5, 234.5, 105.5],
  [707.0, 869.0, 191.0, 89.0],
  [625.5, 1125.0, 234.5, 106.0],
  [707.0, 1381.0, 191.0, 89.0],
  [1624.5, 1404.5, 234.5, 105.5],
  [1485.0, 1660.0, 225.0, 89.0],
  [1207.5, 1852.5, 245.5, 42.5],
];

export function ChoreoLabsLogo() {
  return (
    <span className="brand-logo">
      <svg viewBox="385 349 1480 1552" className="brand-logo__mark" role="img" aria-label="Choreo Labs">
        {MARK_ELLIPSES.map(([cx, cy, rx, ry]) => (
          <ellipse key={`${cx}-${cy}`} cx={cx} cy={cy} rx={rx} ry={ry} fill="currentColor" />
        ))}
      </svg>
      <span className="brand-logo__text">Choreo Labs</span>
    </span>
  );
}
