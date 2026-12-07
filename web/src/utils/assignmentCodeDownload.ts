import fetchWithAuth from "./fetcher";
import {
    AssignmentGrade,
    QuestionGradesResponse,
    StudentQuestionGrade,
    SubmissionDetailsResponse,
} from "../models/grades";

interface ZipEntry {
    path: string;
    content: string;
    directory?: boolean;
}

interface StudentCode {
    student: StudentQuestionGrade;
    code: string | null;
}

const safeFilenamePart = (value: string, fallback: string) => {
    const safe = value
        .normalize("NFKC")
        .replace(/[<>:"/\\|?*\u0000-\u001f]/g, "_")
        .replace(/[. ]+$/g, "")
        .trim();
    return safe && safe !== "." && safe !== ".." ? safe : fallback;
};

const languageExtension = (language: string) => {
    switch (language.toLowerCase()) {
        case "racket": return "rkt";
        case "python": return "py";
        case "java": return "java";
        case "c": return "c";
        default: return safeFilenamePart(language.toLowerCase(), "txt");
    }
};

const commentPrefix = (language: string) => {
    switch (language.toLowerCase()) {
        case "racket": return ";";
        case "python": return "#";
        default: return "//";
    }
};

async function mapWithConcurrency<T, R>(
    items: T[],
    concurrency: number,
    mapper: (item: T, index: number) => Promise<R>,
): Promise<R[]> {
    const results = new Array<R>(items.length);
    let nextIndex = 0;
    const workerCount = Math.min(concurrency, items.length);
    await Promise.all(Array.from({ length: workerCount }, async () => {
        while (true) {
            const index = nextIndex++;
            if (index >= items.length) return;
            results[index] = await mapper(items[index], index);
        }
    }));
    return results;
}

async function fetchQuestionRoster(classroomId: string, questionId: string) {
    const response = await fetchWithAuth(`/api/classroom/${classroomId}/question/${questionId}/grades`);
    if (!response.ok) {
        const detail = await response.text();
        throw new Error(detail || "Could not load student grades");
    }
    return response.json() as Promise<QuestionGradesResponse>;
}

async function fetchStudentCode(classroomId: string, student: StudentQuestionGrade): Promise<StudentCode> {
    if (!student.submission_id) return { student, code: null };

    const response = await fetchWithAuth(`/api/classroom/${classroomId}/submission/${student.submission_id}`);
    if (!response.ok) {
        const detail = await response.text();
        throw new Error(detail || `Could not load code for ${student.student_name}`);
    }
    const details = await response.json() as SubmissionDetailsResponse;
    return { student, code: details.code };
}

const studentComment = (prefix: string, name: string, code: string | null) => {
    const safeName = name.replace(/[\r\n\u0000-\u001f]/g, " ").trim() || "Unknown student";
    const header = [
        `${prefix} ${"-".repeat(76)}`,
        `${prefix} Student: ${safeName}`,
        `${prefix} ${"-".repeat(76)}`,
    ].join("\n");
    const source = code === null ? `${prefix} No submission` : code.replace(/[\r\n]+$/g, "");
    return `${header}\n${source}`;
};

function crc32(bytes: Uint8Array) {
    let crc = 0xffffffff;
    for (const byte of bytes) {
        crc ^= byte;
        for (let bit = 0; bit < 8; bit++) {
            crc = (crc >>> 1) ^ (crc & 1 ? 0xedb88320 : 0);
        }
    }
    return (crc ^ 0xffffffff) >>> 0;
}

function zipEntries(entries: ZipEntry[]) {
    const encoder = new TextEncoder();
    const localParts: Uint8Array[] = [];
    const centralParts: Uint8Array[] = [];
    let localOffset = 0;
    let centralSize = 0;

    for (const entry of entries) {
        const nameBytes = encoder.encode(entry.path);
        const dataBytes = encoder.encode(entry.content);
        const checksum = crc32(dataBytes);
        const localHeader = new Uint8Array(30 + nameBytes.length);
        const localView = new DataView(localHeader.buffer);
        localView.setUint32(0, 0x04034b50, true);
        localView.setUint16(4, 20, true);
        localView.setUint16(6, 0x0800, true);
        localView.setUint16(8, 0, true);
        localView.setUint16(10, 0, true);
        localView.setUint16(12, 33, true);
        localView.setUint32(14, checksum, true);
        localView.setUint32(18, dataBytes.length, true);
        localView.setUint32(22, dataBytes.length, true);
        localView.setUint16(26, nameBytes.length, true);
        localView.setUint16(28, 0, true);
        localHeader.set(nameBytes, 30);

        const centralHeader = new Uint8Array(46 + nameBytes.length);
        const centralView = new DataView(centralHeader.buffer);
        centralView.setUint32(0, 0x02014b50, true);
        centralView.setUint16(4, 20, true);
        centralView.setUint16(6, 20, true);
        centralView.setUint16(8, 0x0800, true);
        centralView.setUint16(10, 0, true);
        centralView.setUint16(12, 0, true);
        centralView.setUint16(14, 33, true);
        centralView.setUint32(16, checksum, true);
        centralView.setUint32(20, dataBytes.length, true);
        centralView.setUint32(24, dataBytes.length, true);
        centralView.setUint16(28, nameBytes.length, true);
        centralView.setUint16(30, 0, true);
        centralView.setUint16(32, 0, true);
        centralView.setUint16(34, 0, true);
        centralView.setUint16(36, 0, true);
        centralView.setUint32(38, entry.directory ? 0x00100000 : 0, true);
        centralView.setUint32(42, localOffset, true);
        centralHeader.set(nameBytes, 46);

        localParts.push(localHeader, dataBytes);
        centralParts.push(centralHeader);
        localOffset += localHeader.length + dataBytes.length;
        centralSize += centralHeader.length;
    }

    const endRecord = new Uint8Array(22);
    const endView = new DataView(endRecord.buffer);
    endView.setUint32(0, 0x06054b50, true);
    endView.setUint16(4, 0, true);
    endView.setUint16(6, 0, true);
    endView.setUint16(8, entries.length, true);
    endView.setUint16(10, entries.length, true);
    endView.setUint32(12, centralSize, true);
    endView.setUint32(16, localOffset, true);
    endView.setUint16(20, 0, true);

    return new Blob([...localParts, ...centralParts, endRecord], { type: "application/zip" });
}

function saveBlob(blob: Blob, filename: string) {
    const url = URL.createObjectURL(blob);
    const link = document.createElement("a");
    link.href = url;
    link.download = filename;
    document.body.appendChild(link);
    link.click();
    link.remove();
    window.setTimeout(() => URL.revokeObjectURL(url), 1000);
}

export async function downloadAssignmentCode(classroomId: string, assignment: AssignmentGrade) {
    const directoryName = safeFilenamePart(assignment.assignment_name, "Assignment");
    const questions = [...assignment.questions].sort((a, b) => a.sort_index - b.sort_index);
    const rosters = await mapWithConcurrency(questions, 6, question =>
        fetchQuestionRoster(classroomId, question.question_id));
    const studentsByQuestion = await mapWithConcurrency(rosters, 6, roster =>
        mapWithConcurrency(roster.grades, 8, student => fetchStudentCode(classroomId, student)));

    const digits = Math.max(2, String(Math.max(0, questions.length - 1)).length);
    const entries: ZipEntry[] = questions.map((question, index) => {
        const prefix = commentPrefix(question.prog_lang);
        const separator = `\n\n${prefix} ${"-".repeat(76)}\n\n`;
        const combinedSource = studentsByQuestion[index]
            .map(student => studentComment(prefix, student.student.student_name, student.code))
            .join(separator);
        const questionName = safeFilenamePart(question.question_name, `Question ${index + 1}`);
        const number = String(index).padStart(digits, "0");
        return {
            path: `${directoryName}/${number}-${questionName}.${languageExtension(question.prog_lang)}`,
            content: combinedSource,
        };
    });

    if (entries.length === 0) entries.push({ path: `${directoryName}/`, content: "", directory: true });
    saveBlob(zipEntries(entries), `${directoryName}.zip`);
}
