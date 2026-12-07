import "../css/GradeSwitcher.css"
import clsx from "clsx";

interface GradeSwitcherProps {
    section: GradeSection;
    onChange: (newSection: GradeSection) => void;
}

export type GradeSection = 'assignments' | 'students' | 'summary';

function GradeSwitcher({section, onChange}: GradeSwitcherProps) {

    return (
        <div id="grade-switcher">
            <button className={clsx("grade-section-button", section === 'assignments' && "grade-section-selected")} onClick={() => onChange('assignments')}>
                Assignments
            </button>
            <button className={clsx("grade-section-button", section === 'students' && "grade-section-selected")} onClick={() => onChange('students')}>
                Students
            </button>
            <button className={clsx("grade-section-button", section === 'summary' && "grade-section-selected")} onClick={() => onChange('summary')}>
                Summary
            </button>
        </div>
    );
}
export default GradeSwitcher;
