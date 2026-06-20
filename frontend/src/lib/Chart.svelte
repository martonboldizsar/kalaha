<script lang="ts">
    interface Series {
        label: string;
        color: string;
        points: { x: number; y: number }[];
    }

    interface Props {
        series: Series[];
        height?: number;
        yMin?: number;
        yMax?: number;
        yFormat?: (v: number) => string;
        title?: string;
    }

    let {
        series,
        height = 220,
        yMin = undefined,
        yMax = undefined,
        yFormat = (v: number) => v.toFixed(2),
        title = "",
    }: Props = $props();

    const width = 640;
    const pad = { top: 16, right: 16, bottom: 28, left: 44 };

    const bounds = $derived.by(() => {
        const xs: number[] = [];
        const ys: number[] = [];
        for (const s of series)
            for (const p of s.points) {
                xs.push(p.x);
                ys.push(p.y);
            }
        const xmin = xs.length ? Math.min(...xs) : 0;
        const xmax = xs.length ? Math.max(...xs) : 1;
        const ymin = yMin ?? (ys.length ? Math.min(...ys) : 0);
        const ymax = yMax ?? (ys.length ? Math.max(...ys) : 1);
        return {
            xmin,
            xmax: xmax === xmin ? xmin + 1 : xmax,
            ymin,
            ymax: ymax === ymin ? ymin + 1 : ymax,
        };
    });

    function sx(x: number): number {
        const { xmin, xmax } = bounds;
        return (
            pad.left +
            ((x - xmin) / (xmax - xmin)) * (width - pad.left - pad.right)
        );
    }
    function sy(y: number): number {
        const { ymin, ymax } = bounds;
        return (
            height -
            pad.bottom -
            ((y - ymin) / (ymax - ymin)) * (height - pad.top - pad.bottom)
        );
    }

    function path(points: { x: number; y: number }[]): string {
        return points
            .map(
                (p, i) =>
                    `${i === 0 ? "M" : "L"}${sx(p.x).toFixed(1)},${sy(p.y).toFixed(1)}`,
            )
            .join(" ");
    }

    const yTicks = $derived.by(() => {
        const { ymin, ymax } = bounds;
        return Array.from(
            { length: 4 },
            (_, i) => ymin + ((ymax - ymin) * i) / 3,
        );
    });
</script>

<figure class="chart">
    {#if title}<figcaption>{title}</figcaption>{/if}
    <svg viewBox={`0 0 ${width} ${height}`} role="img" aria-label={title}>
        {#each yTicks as t (t)}
            <line
                class="grid"
                x1={pad.left}
                x2={width - pad.right}
                y1={sy(t)}
                y2={sy(t)}
            />
            <text class="tick" x={pad.left - 6} y={sy(t) + 3} text-anchor="end"
                >{yFormat(t)}</text
            >
        {/each}
        {#each series as s (s.label)}
            {#if s.points.length}
                <path
                    d={path(s.points)}
                    fill="none"
                    stroke={s.color}
                    stroke-width="2"
                />
            {/if}
        {/each}
    </svg>
    <div class="legend">
        {#each series as s (s.label)}
            <span class="item"
                ><span class="swatch" style:background={s.color}
                ></span>{s.label}</span
            >
        {/each}
    </div>
</figure>

<style>
    .chart {
        margin: 0;
    }
    figcaption {
        font-size: 0.85rem;
        color: var(--muted);
        margin-bottom: 0.3rem;
    }
    svg {
        width: 100%;
        height: auto;
        background: var(--panel-2);
        border: 1px solid var(--border);
        border-radius: 10px;
    }
    .grid {
        stroke: var(--border);
        stroke-width: 1;
    }
    .tick {
        fill: var(--muted);
        font-size: 10px;
    }
    .legend {
        display: flex;
        gap: 1rem;
        flex-wrap: wrap;
        margin-top: 0.4rem;
        font-size: 0.8rem;
        color: var(--muted);
    }
    .item {
        display: flex;
        align-items: center;
        gap: 0.35rem;
    }
    .swatch {
        width: 12px;
        height: 12px;
        border-radius: 3px;
        display: inline-block;
    }
</style>
