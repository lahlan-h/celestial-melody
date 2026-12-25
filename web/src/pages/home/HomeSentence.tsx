import { Fragment } from "react";

import Sentence from "../../components/Sentence";
import Word from "../../components/Word";
import { openSheet } from "../../router/sheets";
import type { SentencePart } from "./sentence";

const STOPS = [".", ","];

/** The parts of the sentence as words to read and words to tap. */
const HomeSentence = ({ parts }: { parts: readonly SentencePart[] }) => {
  /** The full stop or comma that a part begins with belongs to the tappable words before it. */
  const readStop = (index: number): string | undefined => {
    const part = parts[index];
    return typeof part === "string" && typeof parts[index - 1] === "object"
      ? STOPS.find((stop) => part.startsWith(stop))
      : undefined;
  };

  return (
    <Sentence lines={2} isLive>
      {parts.map((part, index) =>
        typeof part === "string" ? (
          <Fragment key={index}>{part.slice(readStop(index)?.length ?? 0)}</Fragment>
        ) : (
          <Word key={index} action={() => openSheet(part.sheet)} stop={readStop(index + 1)}>
            {part.text}
          </Word>
        ),
      )}
    </Sentence>
  );
};

export default HomeSentence;
