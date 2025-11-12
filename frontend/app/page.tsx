"use client";

import { useEffect, useMemo, useState } from "react";
import { scaleSequential } from "d3-scale";
import { interpolateYlOrRd } from "d3-scale-chromatic";
import { Box, Container, Flex, Stack, Text, chakra } from "@chakra-ui/react";
import JapanMap from "@svg-maps/japan";

type PrefectureHeatmap = Record<string, number>;

const MapSvg = chakra("svg");
const MapPath = chakra("path");

type JapanLocation = (typeof JapanMap)["locations"][number];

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
        <Box className="w-10 h-full flex flex-row items-start">
          <Stack
            direction="column"
            align="center"
            justify="center"
            h="full"
            w="full"
            gap={2}
            py={10}
          >
            <Text fontSize="xs" color="gray.500">
              高
            </Text>
            <Box
              role="presentation"
              aria-hidden="true"
              w="8px"
              h="full"
              minH="200px"
              borderRadius="full"
              border="1px solid"
              borderColor="gray.200"
              background={legendGradient}
            />
            <Text fontSize="xs" color="gray.500">
              低
            </Text>
          </Stack>
          <Stack
            direction="column"
            align="center"
            justify="space-between"
            h="full"
            w="full"
            gap={2}
            py={10}
          >
            <Text fontSize="xs" color="gray.500" pt={6}>
              100%
            </Text>
            <Text fontSize="xs" color="gray.500">
              80%
            </Text>
            <Text fontSize="xs" color="gray.500">
              60%
            </Text>
            <Text fontSize="xs" color="gray.500">
              40%
            </Text>
            <Text fontSize="xs" color="gray.500">
              20%
            </Text>
            <Text fontSize="xs" color="gray.500" pb={6}>
              0%
            </Text>
          </Stack>
        </Box>
        <Box className="flex-1 flex items-center justify-center">
          {isClient ? (
            <MapSvg
              viewBox={JapanMap.viewBox}
              className="w-full h-full"
              paddingY={10}
              role="img"
              aria-labelledby="japan-map-title"
            >
              {JapanMap.locations.map((location: JapanLocation) => {
                const englishName = location.name;
                const value = data[englishName];
                return (
                  <MapPath
                    key={location.id}
                    d={location.path}
                    fill={getColor(value)}
                    stroke="#ffffff"
                    strokeWidth={0.5}
                    transition="fill 0.15s ease"
                    _hover={{ fill: "blue.400" }}
                  >
                    <Text>
                      {englishName}
                      {value !== undefined
                        ? `: ${value.toFixed(1)}`
                        : ": データなし"}
                    </Text>
                  </MapPath>
                );
              })}
            </MapSvg>
          ) : (
            <Flex
              align="center"
              justify="center"
              h="400px"
              w="full"
              maxW="600px"
              fontSize="sm"
              color="gray.500"
            >
              地図を読み込み中…
            </Flex>
          )}
          {error && (
            <Text
              mt={4}
              p={3}
              borderRadius="md"
              bg="red.50"
              color="red.700"
              fontSize="sm"
              border="1px solid"
              borderColor="red.100"
            >
              データ取得に失敗しました: {error}
            </Text>
          )}
        </Box>
      </Container>
    </Box>
  );
}
