# SlotSheet

## Line

### R1 無 Wild

計算一條線的 RTP 就好，多條線的 RTP 等同一條線的 RTP

$K$ 三連：
```text
K / WK / WK / X_WK / -
```
$$
P(K3)=P(R_1=K)P(R_2\in\{W,K\})P(R_3\in\{W,K\})P(R_4\notin\{W,K\})
$$
- $P(R_i=K)$：第 $i$ 輪的線上出現 $K$ 的機率

### R1 有 Wild

連線組合可以拆為三塊：

1. $K$ 連線：只會拿 $K$ 獎，如 `K K K X_WK -`
2. $K  / W$ 混合連線：同時可能符合 $K$ 獎與 $W$ 獎，要比較 $K$ 獎與 $W$ 獎取較高者，如 `W W K X_WK -`
3. $W$ 連線：只會拿 $W$ 獎，如 `W W W S -`

## Scatter

### 視窗內每軸只有一個 Scatter

前三軸 S：
```text
3S / 3S / 3S / X_3S / X_3S
```
$$
P(S_1S_2S_3\bar S_4\bar S_5)=3P(R_1=S)\cdot3P(R_2=S)\cdot3P(R_3=S)\cdot\left(1-3P(R_4=S)\right)\cdot\left(1-3P(R_5=S)\right)
$$
- $3P(R_1=S)$：第 $i$ 輪出現 $S$ 的機率

## FG

單一 free spin 含 retrigger 後的平均 spin 次數為：
$$
X
= \frac{1}{1 - \sum_j p_j s_j}
$$
- $p_j = P(\text{fg spin 出現 } j \text{ 個 scatter})$
- $s_j = \text{fg 中出現 } j \text{ 個 scatter 時，retrigger 給的 free spins 數}$


每次 base spin 中，出現 $j$ 個 scatter觸發貢獻的平均 fg spin 次數：
$$
Y_j
= q_j \cdot t_j \cdot X
$$
- $q_j = P(\text{base spin 出現 } j \text{ 個 scatter})$
- $t_j = \text{base game 中出現 } j \text{ 個 scatter 時，觸發給的初始 free spins 數}$

$$RTP_{fg} = \left( \sum_j Y_j \right) \cdot r_{fg}$$
- $r_{fg} = \text{單一 free spin 的平均 RTP}$

$$RTP_{total} = RTP_{base} + RTP_{fg}$$

## Way

Way Game 算的不是「出現機率」，而是一次 spin 產生的 ways 期望值

$K$ 三連：
```text
WK / WK / WK / X_WK / -
```
$$
E[N_{K3}]
=
E[WK_1]E[WK_2]E[WK_3]P(WK_4=0)
$$
- $N_{K3}$：一次 spin 產生的 $K$ 三連 ways 數
- $WK_i$：第 $i$ 輪出現幾個有效符號
- $P(WK_4 = 0)$：第 4 輪沒有任何可接續 $K$ 的符號，因此 $K$ ways 停在三連

$$
RTP_{K3} = E[N_{K3}] \cdot \frac{\text{Pay}_{K3}}{\text{Coin}}
$$

## Independent Reels

同欄相同輪帶時：每條 line 的 RTP 相同，只要算一條線即可。

同欄不同輪帶時：每條 line 的 RTP 可能不同，必須逐條計算後取平均。

## Cascading Reels

$$V(S_t) = W(S_t) + \mathbb{1}\{W(S_t)>0\} V(S_{t+1})$$
- $S_t$：第  $t$  次 cascade 前的完整遊戲狀態
- $W(S_t)$：盤面的總得分，不是單線得分
- $S_{t+1}$：消除、掉落、補符號後的新狀態
- $V(s)$：從狀態 $s$ 開始，包含後續 cascades 的期望總得分

實務上通常會：Monte Carlo simulation

## Binomial Distribution

Binomial distribution:
$$
P(X=k)=\binom{n}{k}p^k(1-p)^{n-k}
$$
Multinomial distribution:
$$
P(N_1=n_1,\ldots,N_m=n_m)
= \frac{n!}{n_1!\cdots n_m!}\prod_{i=1}^m p_i^{n_i}
$$

## Markov Chain

描述一個系統在不同狀態之間轉移的機率
$$v_n=M^n \times v_0$$
- $M_{i,j}=P(\text{next}=i \mid \text{current}=j)$

## Sticky Wild

第一層：對 32 種 Sticky 狀態，分別計算單一 Free Spin 的 RTP。  
第二層：對每一把 Free Spin，用該把的狀態機率加權 32 個狀態 RTP。

K 三連
```text
WK / WK / WK / X_WK / -
```
$$
\begin{aligned}
P_t(K3)
&= \sum_s P_t(S=s)
P(R_1 \in WK \mid S=s)
P(R_2 \in WK \mid S=s) \, \times \\
&\qquad \quad
P(R_3 \in WK \mid S=s)
P(R_4 \in X\_WK \mid S=s)
\end{aligned}
$$
- $S$ ： sticky wild 狀態，表示針對該連線各輪是否有 sticky wild，如 `(0, 1, 0, 0, 1)`
	- $S_i=1$：第 $i$ 輪位置已黏住 Wild
	- $S_i=0$：第 $i$ 輪位置尚未黏住 Wild
- $P_t(\cdot)$ ：第 $t$ 把 Free Spin 開始時，某事件 / 狀態的機率
- 例子
	- $P(R_i \in WK \mid S_i=1)=1$
	- $P(R_i \in X\_WK \mid S_i=1)=0$
	- $P(R_i \in WK \mid S_i=0) = P(R_i \in WK)$
	- $P(R_i \in X\_WK \mid S_i=0) = P(R_i \notin WK)$

State Probability：
$$q_i = P(R_i \in X\_W)$$
$$
P_t(S_i=0) = q_i^{t-1}
$$
$$
P_t(S_i=1) = 1 - q_i^{t-1}
$$
$$
P_t(S=s)
=
\prod_i
P_t(S_i=s_i)
$$

## Random Wild

第一層：對單條線的 32 種 Random Wild 狀態，分別計算單次 Spin RTP。  
第二層：依全盤 Random Wild 數量與狀態機率，加權這 32 個狀態 RTP。

K 三連
```text
WK / WK / WK / X_WK / -
```
$$
\begin{aligned}
P(K3\mid S=s)
&=
P(R_1\in WK\mid S=s)
P(R_2\in WK\mid S=s) \, \times \\
&\qquad \quad
P(R_3\in WK\mid S=s)
P(R_4\in X\_WK\mid S=s)
\end{aligned}
$$
- $S$：單條線的 Random Wild 狀態，如 $(0, 1, 0, 0, 1)$
	- $S_i=1$：第 $i$ 輪的線上位置被 Random Wild 覆蓋
	- $S_i=0$：第 $i$ 輪的線上位置未被覆蓋
- $r_s=RTP(S=s)$：狀態 $s$ 下的完整單線 RTP

State Probability：

- $N$：全盤位置數
- $L$：單條線的位置數
- $K$：全盤 Random Wild 數量
- $m(s)$：狀態 $s$ 在線上的 Random Wild 數量

$$
P(S=s\mid K=k)
=
\frac{\binom{N-L}{k-m(s)}}{\binom{N}{k}}
$$

令 $p_k=P(K=k)$，Random Wild 模式的 RTP 為：
$$
RTP_{\text{random}}
=
\sum_k p_k
\sum_s P(S=s\mid K=k)\,r_s
$$

## Mega Symbol

假設 Mega Symbol 位於中間三輪，幾種覆蓋狀態：0、上3、下3、上6、下6、9 的格子

K 三連
```text
WK / WK / WK / X_WK / -
```
$$
\begin{aligned}
P_l(K3)
&= \sum_s P(S=s)
P_l(R_1 \in WK)
P_l(R_2 \in WK \mid M,\text{pattern}(l, s)_1) \, \times \\
&\qquad \quad
P_l(R_3 \in WK \mid M,\text{pattern}(l, s)_2)
P_l(R_4 \in X\_WK \mid M,\text{pattern}(l, s)_3)
\end{aligned}
$$
- $S$ ： mega symbol 狀態；圖案 ($M$) 、中間三輪的覆蓋狀態
- $\text{pattern}(l, s)$：連線 $l$ 的中間三輪覆蓋狀態
	- $\text{pattern}(l, s)_j = 1$：中間三輪第 $j$ 輪該連線位置被 mega symbol 覆蓋
	- $\text{pattern}(l, s)_j = 0$：中間三輪第 $j$ 輪該連線位置沒有被 mega symbol 覆蓋
- $P_l(\cdot)$ ：連線 $l$ 的機率
- 例子 (對中間三輪)：
	- $P(R_i \in WK \mid \text{pattern}(l, s)_i = 1) = \mathbf{1}\{M \in WK\}$
	- $P(R_i \in X\_WK \mid \text{pattern}(l, s)_i = 1) = \mathbf{1}\{M \in X\_WK\}$
	- $P(R_i \in WK \mid \text{pattern}(l, s)_i = 0) = P(R_i \in WK)$
	- $P(R_i \in X\_WK \mid \text{pattern}(l, s)_i = 0) = P(R_i \notin WK)$

## Expanding Wild

計算方式不是另外列狀態加權，而是先把每條線、每輪的符號次數改成「展開後的有效次數」，再套回一般 line pay 公式
1. 取得該 Stop 對應的完整可見視窗
2. 判斷視窗內是否包含 Expanding Wild
3. 若包含 W，該 Reel 在這條線上的有效 Symbol 為 `W`
4. 若不包含 W，使用 Payline 經過位置原本的 Symbol

K 三連
```text
WK / WK / WK / X_WK / -
```
$$P_l(K3) = \tilde P_l(R_1 \in WK)\, \tilde P_l(R_2 \in WK)\, \tilde P_l(R_3 \in WK)\, \tilde P_l(R_4 \in X\_WK)$$
- $l$：指定 payline
- $\tilde P$ ：已經把 Expanding Wild 折算進去後的有效機率

## Middle Row Expanding Wild

計算方式不是另外列狀態加權，而是先把每條線、每輪的符號次數改成「展開後的有效次數」，再套回一般 line pay 公式

Middle Row Expanding Wild 與一般 Expanding Wild 的差異是：只有 Wild 出現在該輪的中間格時才會展開；若 Wild 出現在上格或下格，則只視為一般 Wild

K 三連
```text
WK / WK / WK / X_WK / -
```
$$P_l(K3) = \tilde P_l(R_1 \in WK)\, \tilde P_l(R_2 \in WK)\, \tilde P_l(R_3 \in WK)\, \tilde P_l(R_4 \in X\_WK)$$
- $l$：指定 payline
- $\tilde P$ ：已經把 Expanding Wild 折算進去後的有效機率

## Super Stack

計算方式為先把 `SS` 依照轉換權重，折算成各圖案的有效平均個數，再套回一般 line pay 公式

K 三連
```text
WK / WK / WK / X_WK / -
````
$$P(K3) = \tilde P(R_1 \in WK)\, \tilde P(R_2 \in WK)\, \tilde P(R_3 \in WK)\, \tilde P(R_4 \in X\_WK)$$
- $\tilde P$：把 Super Stack 轉換權重折算進去後的有效機率

## Wild Multiplier

連線組合可以拆為兩類：

1. K 連線：不含 Wild
2. 含 Wild 的得分連線：需另外計算該條線通過幾個 Wild，並乘上對應倍率

$$ RTP = \sum_p P(p)\, Pay(p)\, M^{N_W(p)} $$
- $p$：確切的 Symbol/W position pattern
- $N_W(p)$：中獎部分包含的 Wild 數量
- $M$：每顆 Wild 的倍率

## Megaways

K 三連
```text
WK / WK / WK / X_WK / -
```
$$
E[N_{K3}]
=
E[WK_1]E[WK_2]E[WK_3]P(WK_4=0)
$$

$$E[WK_i] = WK_{i,\text{count}} \cdot E[H_i]$$
- $WK_i$：第 $i$ 輪中可當作 K 的有效 ways 數
- $WK_{i,\text{count}}$：第 $i$ 輪 reel strip 中，屬於 $WK$ 的次數
- $E[H_i]$：第 $i$ 輪平均顯示高度

$$
P(WK_i=0)
=
\sum_h P(H_i=h)\,P(WK_i=0\mid H_i=h)
$$
- 第 $i$ 輪視窗中完全沒有 $W$ 或 $K$ 的機率，需對不同高度加權平均
