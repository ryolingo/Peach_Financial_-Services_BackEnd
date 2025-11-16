import { Box, Stack, Text } from "@chakra-ui/react";

interface HeatmapBarsProps {
  legendGradient: string;
}

const HeatmapBars = ({ legendGradient }: HeatmapBarsProps) => (
  <Box className="flex h-full w-10 flex-row items-start">
    <Stack className="flex h-full w-full flex-col items-center justify-center gap-2 py-10">
      <Text className="text-xs text-gray-500">高</Text>
      <Box
        role="presentation"
        aria-hidden="true"
        className="h-full min-h-[200px] w-2 rounded-full border border-gray-200"
        style={{ background: legendGradient }}
      />
      <Text className="text-xs text-gray-500">低</Text>
    </Stack>
    <Stack className="flex h-full w-full flex-col items-center justify-between gap-2 py-10">
      <Text className="pt-6 text-xs text-gray-500">100%</Text>
      <Text className="text-xs text-gray-500">80%</Text>
      <Text className="text-xs text-gray-500">60%</Text>
      <Text className="text-xs text-gray-500">40%</Text>
      <Text className="text-xs text-gray-500">20%</Text>
      <Text className="pb-6 text-xs text-gray-500">0%</Text>
    </Stack>
  </Box>
);

export default HeatmapBars;
