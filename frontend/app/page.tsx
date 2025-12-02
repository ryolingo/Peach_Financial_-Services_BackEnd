"use client";

import { useEffect, useMemo, useState } from "react";
import { scaleSequential } from "d3-scale";
import { interpolateYlOrRd } from "d3-scale-chromatic";
import { Box, Container } from "@chakra-ui/react";
import HeatmapBars from "./components/HeatmapBars";
import JapanMap, { type PrefectureHeatmap } from "./components/JapanMap";

export default function Home() {
  const [isClient, setIsClient] = useState(false);
  const [data, setData] = useState<PrefectureHeatmap>({});
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    setIsClient(true);
  }, []);

  useEffect(() => {
    const fetchData = async () => {
      try {
        const response = await fetch("/test.json");
        if (!response.ok) {
          throw new Error(`HTTP ${response.status}`);
        }
        const json = (await response.json()) as PrefectureHeatmap;
        setData(json);
      } catch (err) {
        setError(err instanceof Error ? err.message : "Unknown error");
      }
    };

    if (isClient) {
      fetchData();
    }
  }, [isClient]);

  const colorScale = useMemo(
    () => scaleSequential(interpolateYlOrRd).domain([0, 2]),
    []
  );

  const getColor = (value: number | undefined) => {
    if (value === undefined) return "#f5f5f5";
    const clamped = Math.min(2, Math.max(0, value));
    return colorScale(clamped);
  };

  const legendGradient = useMemo(() => {
    const stops = Array.from({ length: 9 }, (_, index) => {
      const ratio = index / 8;
      const value = ratio * 2;
      return `${colorScale(value)} ${ratio * 100}%`;
    }).join(", ");
    return `linear-gradient(to top, ${stops})`;
  }, [colorScale]);

  return (
    <Box as="main">
      <Container className="w-screen h-screen flex flex-row">
        <HeatmapBars legendGradient={legendGradient} />
        <JapanMap
          isClient={isClient}
          data={data}
          getColor={getColor}
          error={error}
        />
      </Container>
    </Box>
  );
}
