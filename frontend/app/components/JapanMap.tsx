import { Box, Flex, Text, chakra } from "@chakra-ui/react";
import JapanMapData from "@svg-maps/japan";

export type PrefectureHeatmap = Record<string, number>;

const MapSvg = chakra("svg");
const MapPath = chakra("path");

type JapanLocation = (typeof JapanMapData)["locations"][number];

interface JapanMapProps {
  isClient: boolean;
  data: PrefectureHeatmap;
  getColor: (value: number | undefined) => string;
  error: string | null;
}

const JapanMap = ({ isClient, data, getColor, error }: JapanMapProps) => (
  <Box className="flex-1 flex items-center justify-center">
    {isClient ? (
      <MapSvg
        viewBox={JapanMapData.viewBox}
        className="h-full w-full py-10"
        role="img"
        aria-labelledby="japan-map-title"
      >
        {JapanMapData.locations.map((location: JapanLocation) => {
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
                {value !== undefined ? `: ${value.toFixed(1)}` : ": データなし"}
              </Text>
            </MapPath>
          );
        })}
      </MapSvg>
    ) : (
      <Flex className="flex h-[400px] w-full max-w-[600px] items-center justify-center text-sm text-gray-500">
        地図を読み込み中…
      </Flex>
    )}
    {error && (
      <Text className="mt-4 rounded-md border border-red-100 bg-red-50 p-3 text-sm text-red-700">
        データ取得に失敗しました: {error}
      </Text>
    )}
  </Box>
);

export default JapanMap;
