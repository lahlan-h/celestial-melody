import { useState } from "react";
import type { FormEvent } from "react";

import { setReadingTarget, useBooks } from "../../../api/books";
import { toApiError } from "../../../api/client";
import type { Books } from "../../../api/types";
import Actions from "../../../components/Actions";
import Field from "../../../components/Field";
import Note from "../../../components/Note";
import Placeholder from "../../../components/Placeholder";
import PrimaryButton from "../../../components/PrimaryButton";
import Problem from "../../../components/Problem";
import Sheet, { useLeaveSheet } from "../../../components/Sheet";
import TextButton from "../../../components/TextButton";
import WhenLoaded from "../../../components/WhenLoaded";
import { LARGEST_TARGET } from "../draft";

/** How many books are to be read this year, if any number. */
const ReadingTarget = () => {
  const books = useBooks();

  return (
    <Sheet title="Target for the year" exit="cancel">
      <WhenLoaded
        resource={books}
        failure="The target couldn't be loaded."
        placeholder={<Placeholder kind="rows" count={2} />}
        isPart
      >
        {(all) => <TargetForm {...all} />}
      </WhenLoaded>
    </Sheet>
  );
};

const TargetForm = ({ target, years }: Books) => {
  const leave = useLeaveSheet();
  // Last year's is the likeliest, and is only a suggestion until it is saved
  const [typed, setTyped] = useState(String(target ?? years[0]?.target ?? ""));
  const [underWay, setUnderWay] = useState<"save" | "remove" | null>(null);
  const [problem, setProblem] = useState("");
  const isBusy = underWay !== null;

  const save = async (action: "save" | "remove", wanted: number | null) => {
    setUnderWay(action);
    setProblem("");
    try {
      await setReadingTarget(wanted);
      leave();
    } catch (error) {
      setProblem(toApiError(error).message);
    }
    setUnderWay(null);
  };

  const submit = (event: FormEvent) => {
    event.preventDefault();
    if (isBusy || typed === "") return;
    void save("save", Number(typed));
  };

  return (
    <form onSubmit={submit}>
      <Field
        type="digits"
        label="Books to read this year"
        value={typed}
        setValue={setTyped}
        maxLength={String(LARGEST_TARGET).length}
        disabled={isBusy}
      />
      <Note isSmall>
        At the target the great lily on the pond opens. At twice the target the whole garden is in flower under a sky
        full of stars.
      </Note>
      <Problem text={problem} />
      <Actions>
        <PrimaryButton text="Save" busyText="Saving…" isBusy={underWay === "save"} disabled={isBusy || typed === ""} />
        {target !== null && (
          <TextButton
            text="No target"
            busyText="Saving…"
            isBusy={underWay === "remove"}
            disabled={isBusy}
            action={() => void save("remove", null)}
          />
        )}
      </Actions>
    </form>
  );
};

export default ReadingTarget;
