import { Box, Text } from "@chakra-ui/react";

interface TooltipsProps {
  x: number;
  y: number;
  isVisible: boolean;
  prefectureName: string;
  value: number | undefined;
}

const Tooltips = ({
  x,
  y,
  isVisible,
  prefectureName,
  value,
}: TooltipsProps) => {
  if (!isVisible) {
    return null;
  }

  return (
    <Box
      role="status"
      aria-live="polite"
      className="pointer-events-none absolute z-10 min-w-fit flex items-center justify-center rounded-md bg-white/90 shadow-xl ring-1 ring-black/5 backdrop-blur gap-2"
      style={{
        left: x,
        top: y,
        transform: "translate(-50%, calc(-100% - 12px))",
      }}
    >
      <Text className="text-xs font-semibold text-gray-900">
        {prefectureName}
      </Text>
      <Text className="text-xs text-gray-700">
        {value !== undefined ? `${value.toFixed(1)}%` : "データなし"}
      </Text>
    </Box>
  );
};

export default Tooltips;
