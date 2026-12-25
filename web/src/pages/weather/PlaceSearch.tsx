import { useEffect, useState } from "react";

import { toApiError } from "../../api/client";
import type { Place } from "../../api/types";
import { useResource } from "../../api/useResource";
import Field from "../../components/Field";
import Note from "../../components/Note";
import OpenRow from "../../components/OpenRow";
import Placeholder from "../../components/Placeholder";
import Problem from "../../components/Problem";
import WhenLoaded from "../../components/WhenLoaded";
import { describePlace } from "../../display/describePlace";

// The search service answers nothing shorter
const SHORTEST_QUERY = 2;
const LONGEST_QUERY = 100;
/** How many places the display gives back of those with a name. */
const MOST_FOUND = 8;
const HINT = "Try the town alone, or put a comma before its state: Springfield, Queensland.";
// Long enough that a name being typed is one search rather than one for every letter
const PAUSE_MS = 400;

interface PlaceSearchProps {
  label: string;
  /** Puts the cursor in the box, where the owner has just asked for it. */
  autoFocus: boolean;
  /** Throws the reason when the display does not take it. */
  choose: (place: Place) => Promise<void>;
}

/** Finds a place by its name. What was typed stays until a place has been taken. */
const PlaceSearch = ({ label, autoFocus, choose }: PlaceSearchProps) => {
  const [typed, setTyped] = useState("");
  const [query, setQuery] = useState("");
  const [isChoosing, setIsChoosing] = useState(false);
  const [problem, setProblem] = useState("");
  const wanted = typed.trim().length < SHORTEST_QUERY ? "" : typed.trim();

  useEffect(() => {
    const pause = setTimeout(() => setQuery(wanted), PAUSE_MS);
    return () => clearTimeout(pause);
  }, [wanted]);

  const places = useResource<Place[]>(query && `/api/weather/places?q=${encodeURIComponent(query)}`);

  const pick = async (place: Place) => {
    if (isChoosing) return;
    setIsChoosing(true);
    setProblem("");
    try {
      await choose(place);
    } catch (error) {
      setProblem(toApiError(error).message);
    }
    setIsChoosing(false);
  };

  return (
    <>
      <form
        role="search"
        onSubmit={(event) => {
          event.preventDefault();
          setQuery(wanted);
        }}
      >
        <Field
          type="search"
          label={label}
          value={typed}
          setValue={setTyped}
          placeholder="Town or city"
          maxLength={LONGEST_QUERY}
          autoFocus={autoFocus}
        />
      </form>
      <Problem text={problem} />
      {query !== "" && wanted !== "" && (
        <WhenLoaded
          resource={places}
          failure="The search didn't work."
          placeholder={<Placeholder kind="rows" count={2} />}
          isPart
        >
          {(found) =>
            found.length === 0 ? (
              <Note>No place found with that name. {HINT}</Note>
            ) : (
              <>
                {found.map((place) => (
                  <OpenRow
                    key={`${place.latitude},${place.longitude}`}
                    name={place.name}
                    note={describePlace(place)}
                    action={() => void pick(place)}
                  />
                ))}
                {found.length === MOST_FOUND && <Note isSmall>Not the one you mean? {HINT}</Note>}
              </>
            )
          }
        </WhenLoaded>
      )}
    </>
  );
};

export default PlaceSearch;
