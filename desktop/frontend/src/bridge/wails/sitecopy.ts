import {
  Service,
  SiteCopyCreateRequest as BoundSiteCopyCreateRequest,
  SiteCopyPrepareRequest as BoundSiteCopyPrepareRequest,
  SiteCopyReviewRequest as BoundSiteCopyReviewRequest,
} from "../../../bindings/github.com/omasiv/app/core/api";
import type {
  Bridge,
  SiteCopyCreateRequest,
  SiteCopyPlan,
  SiteCopyPrepareRequest,
  SiteCopyResult,
  SiteCopyReview,
  SiteCopyReviewRequest,
} from "@omasiv/bridge";

// Site copy: prepare a copy of a site, review it, then create it.

export const sitecopyBridge = {
  prepareSiteCopy: async (request: SiteCopyPrepareRequest) =>
    (await Service.PrepareSiteCopy(
      new BoundSiteCopyPrepareRequest(request),
    )) as unknown as SiteCopyPlan,
  reviewSiteCopy: async (request: SiteCopyReviewRequest) =>
    (await Service.ReviewSiteCopy(
      new BoundSiteCopyReviewRequest(request as unknown as Partial<BoundSiteCopyReviewRequest>),
    )) as unknown as SiteCopyReview,
  createSiteCopy: async (request: SiteCopyCreateRequest) =>
    (await Service.CreateSiteCopy(
      new BoundSiteCopyCreateRequest(request as unknown as Partial<BoundSiteCopyCreateRequest>),
    )) as unknown as SiteCopyResult,
  getSiteCopyOperation: async (operationId: string) =>
    (await Service.GetSiteCopyOperation(operationId)) as unknown as SiteCopyResult,
} satisfies Partial<Bridge>;
