import { useState } from "react";
import { AddSubmission, AssignmentGrade, QuestionGrade, QuestionGradesResponse, QuestionSubmission, SaveManualGrade } from "../../models/grades";
import { downloadAssignmentCode } from "../../utils/assignmentCodeDownload";
import BlueButton from "../../components/buttons/BlueButton";
import "../css/AssignmentGradePanel.css"
import ExpandPanel from "./ExpandPanel";
import QuestionGradePanel from "./QuestionGradePanel";

interface AssignmentGradePanelProps {
    assignmentGrade: AssignmentGrade;
    updateSubmission: (submissionId: string | null, changes: Partial<QuestionSubmission>, studentId?: string) => void;
    classroomId: string;
    addSubmission: AddSubmission;
    setQuestionGrades: (questionGrades: QuestionGradesResponse) => void;
    saveManualGrade: SaveManualGrade;
}

function AssignmentGradePanel({assignmentGrade, updateSubmission, classroomId, addSubmission, setQuestionGrades, saveManualGrade}: AssignmentGradePanelProps) {
    const [downloading, setDownloading] = useState(false);
    const [downloadError, setDownloadError] = useState("");

    const handleDownloadCode = async () => {
        setDownloading(true);
        setDownloadError("");
        try {
            await downloadAssignmentCode(classroomId, assignmentGrade);
        } catch (error) {
            setDownloadError(error instanceof Error ? error.message : "Could not download assignment code");
        } finally {
            setDownloading(false);
        }
    };

    const questionToPanels = () => {
        return assignmentGrade.questions.map((questionGrade: QuestionGrade) => {
            return <QuestionGradePanel key={questionGrade.question_id} questionGrade={questionGrade} updateSubmission={updateSubmission} classroomId={classroomId} addSubmission={addSubmission} setQuestionGrades={setQuestionGrades} saveManualGrade={saveManualGrade} />
        });
    };
    return (
        <>
            <ExpandPanel title={assignmentGrade.assignment_name} headerAction={
                <BlueButton type="button" className="download-code-button" disabled={downloading} onClick={() => void handleDownloadCode()}>
                    {downloading ? "Downloading..." : "Download code"}
                </BlueButton>
            }>
                {...questionToPanels()}
            </ExpandPanel>
            {downloadError && <div className="download-code-error" role="alert">{downloadError}</div>}
        </>
    );
}

export default AssignmentGradePanel;
